package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"plata_go_engineer_test_assignment/internal/adapter/repository"
	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/exchangerates"
)

type rateSourceFunc func(context.Context, string) (exchangerates.ExchangeRate, error)

func (f rateSourceFunc) Latest(ctx context.Context, pair string) (exchangerates.ExchangeRate, error) {
	return f(ctx, pair)
}

type testQueue struct {
	repository.QuoteUpdateRepository
	pending *domain.QuoteUpdate
	ready   *domain.QuoteUpdate
	failed  string
	stop    context.CancelFunc
}

func (r *testQueue) Create(_ context.Context, q *domain.QuoteUpdate) (string, error) {
	r.pending = domain.NewQuoteUpdate("42", q.Code())
	return r.pending.ID(), nil
}

func (r *testQueue) GetPending(context.Context) (*domain.QuoteUpdate, error) {
	if r.pending == nil {
		return nil, sql.ErrNoRows
	}
	return r.pending, nil
}

func (r *testQueue) Update(_ context.Context, q *domain.QuoteUpdate) error {
	r.ready, r.pending = q, nil
	r.stop()
	return nil
}

func (r *testQueue) MarkFailed(_ context.Context, id string) error {
	r.failed, r.pending = id, nil
	r.stop()
	return nil
}

func TestUpdateIsProcessedByWorker(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := &testQueue{stop: cancel}
	want := exchangerates.ExchangeRate{Price: 17.25, UpdatedAt: time.Unix(1700000000, 0).UTC()}
	calls := 0
	rates := rateSourceFunc(func(_ context.Context, code string) (exchangerates.ExchangeRate, error) {
		calls++
		if code != "USD/MXN" {
			t.Fatalf("unexpected pair %q", code)
		}
		return want, nil
	})
	id, err := NewQuoteUpdateService(repo, rates).Update(ctx, domain.NewQuoteUpdate("", "USD/MXN"))
	if err != nil || id != "42" || calls != 0 {
		t.Fatalf("enqueue: id=%q, err=%v, API calls=%d", id, err, calls)
	}
	// A restarted service has no buffered signal, but still drains saved work.
	NewQuoteUpdateService(repo, rates).RunWorker(ctx)
	if calls != 1 || repo.ready == nil || repo.ready.ID() != id || repo.ready.Price() != want.Price || !repo.ready.UpdatedAt().Equal(want.UpdatedAt) {
		t.Fatal("worker did not save the provider's quote under the accepted ID")
	}
}

func TestWorkerMarksProviderFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := &testQueue{stop: cancel, pending: domain.NewQuoteUpdate("41", "USD/MXN")}
	rates := rateSourceFunc(func(context.Context, string) (exchangerates.ExchangeRate, error) {
		return exchangerates.ExchangeRate{}, errors.New("rate unavailable")
	})
	NewQuoteUpdateService(repo, rates).RunWorker(ctx)
	if repo.failed != "41" || repo.ready != nil {
		t.Fatal("expected the pending request to be marked failed")
	}
}
