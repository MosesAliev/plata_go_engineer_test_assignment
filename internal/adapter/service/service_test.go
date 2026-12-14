package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/exchangerates"
)

type rateSourceFunc func(context.Context, string) (exchangerates.ExchangeRate, error)

func (f rateSourceFunc) Latest(ctx context.Context, pair string) (exchangerates.ExchangeRate, error) {
	return f(ctx, pair)
}

type testQueue struct {
	Repository
	pending *domain.QuoteUpdate
	ready   *domain.QuoteUpdate
	failed  string
	stop    context.CancelFunc
}

type lookupRepo struct {
	Repository
	byID   func(context.Context, *domain.QuoteUpdate) (float64, time.Time, error)
	latest func(context.Context, string) (float64, time.Time, error)
}

func (r lookupRepo) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	return r.byID(ctx, q)
}

func (r lookupRepo) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	return r.latest(ctx, code)
}

func TestGetUpdateById(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"ready", nil},
		{"pending", domain.ErrQuotePending},
		{"failed", domain.ErrQuoteFailed},
		{"not found", sql.ErrNoRows},
		{"repository error", errors.New("database unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			q := domain.NewQuoteUpdate("42", "")
			updatedAt := time.Unix(1700000000, 0).UTC()
			repo := lookupRepo{byID: func(gotCtx context.Context, got *domain.QuoteUpdate) (float64, time.Time, error) {
				if gotCtx != ctx || got.ID() != q.ID() {
					t.Fatal("repository received the wrong context or update ID")
				}
				return 17.25, updatedAt, tc.err
			}}
			price, date, err := NewService(repo, nil).GetUpdateById(ctx, q)
			checkLookupResult(t, price, date, err, 17.25, updatedAt, tc.err)
		})
	}
}

func TestGetLastQuote(t *testing.T) {
	for _, tc := range []struct {
		name, input, wantCode string
		err                   error
	}{
		{"ready", "USD/MXN", "USD/MXN", nil},
		{"lowercase", "eur/mxn", "EUR/MXN", nil},
		{"surrounding spaces", "  USD/EUR  ", "USD/EUR", nil},
		{"not found", "USD/MXN", "USD/MXN", sql.ErrNoRows},
		{"repository error", "EUR/MXN", "EUR/MXN", errors.New("database unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			updatedAt := time.Unix(1700000000, 0).UTC()
			repo := lookupRepo{latest: func(gotCtx context.Context, code string) (float64, time.Time, error) {
				if gotCtx != ctx || code != tc.wantCode {
					t.Fatalf("unexpected lookup for %q, want request context and %q", code, tc.wantCode)
				}
				return 19.75, updatedAt, tc.err
			}}
			price, date, err := NewService(repo, nil).GetLastQuote(ctx, tc.input)
			checkLookupResult(t, price, date, err, 19.75, updatedAt, tc.err)
		})
	}
}

func checkLookupResult(t *testing.T, price float64, date time.Time, err error, wantPrice float64, wantDate time.Time, wantErr error) {
	t.Helper()
	if wantErr != nil {
		wantPrice, wantDate = 0, time.Time{}
	}
	if !errors.Is(err, wantErr) || price != wantPrice || !date.Equal(wantDate) {
		t.Fatalf("got (%v, %v, %v), want (%v, %v, %v)", price, date, err, wantPrice, wantDate, wantErr)
	}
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
	id, err := NewService(repo, rates).Update(ctx, domain.NewQuoteUpdate("", "USD/MXN"))
	if err != nil || id != "42" || calls != 0 {
		t.Fatalf("enqueue: id=%q, err=%v, API calls=%d", id, err, calls)
	}

	// После перезапуска в канале нет сигнала, но сервис всё равно обрабатывает сохранённые заявки.
	NewService(repo, rates).RunWorker(ctx)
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
	NewService(repo, rates).RunWorker(ctx)
	if repo.failed != "41" || repo.ready != nil {
		t.Fatal("expected the pending request to be marked failed")
	}
}
