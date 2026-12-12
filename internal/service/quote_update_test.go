package service

import (
	"context"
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

type updateRepoFunc func(*domain.QuoteUpdate) (string, error)

func (f updateRepoFunc) Update(q *domain.QuoteUpdate) (string, error) {
	return f(q)
}

func (updateRepoFunc) GetUpdateById(*domain.QuoteUpdate) (float64, time.Time, error) {
	panic("unexpected GetUpdateById call")
}

func (updateRepoFunc) GetLastQuote(context.Context, string) (float64, time.Time, error) {
	panic("unexpected GetLastQuote call")
}

func TestQuoteUpdatePassesLatestRateToRepository(t *testing.T) {
	const pair = "USD/MXN"
	q := domain.NewQuoteUpdate("", pair)
	rate := exchangerates.ExchangeRate{Price: 17.25, UpdatedAt: time.Unix(1700000000, 0).UTC()}
	rates := rateSourceFunc(func(_ context.Context, code string) (exchangerates.ExchangeRate, error) {
		if code != pair {
			t.Fatalf("requested pair %q, want %q", code, pair)
		}

		return rate, nil
	})
	repo := updateRepoFunc(func(got *domain.QuoteUpdate) (string, error) {
		if got != q || got.Price() != rate.Price || !got.UpdatedAt().Equal(rate.UpdatedAt) {
			t.Fatal("repository did not receive the original quote with the provider's price and timestamp")
		}

		return "quote-id", nil
	})
	id, err := NewQuoteUpdateService(repo, rates).Update(t.Context(), q)
	if err != nil || id != "quote-id" {
		t.Fatalf("Update returned (%q, %v), want (quote-id, nil)", id, err)
	}
}

func TestQuoteUpdatePreservesQuoteOnRateError(t *testing.T) {
	q := domain.NewQuoteUpdate("", "EUR/MXN")
	previousTime := time.Unix(1690000000, 0).UTC()
	q.ApplyRate(19.5, previousTime)
	wantErr := errors.New("rate unavailable")
	rates := rateSourceFunc(func(context.Context, string) (exchangerates.ExchangeRate, error) {
		return exchangerates.ExchangeRate{}, wantErr
	})
	repo := updateRepoFunc(func(*domain.QuoteUpdate) (string, error) {
		t.Fatal("repository called after rate lookup failed")
		return "", nil
	})
	id, err := NewQuoteUpdateService(repo, rates).Update(t.Context(), q)
	if id != "" || !errors.Is(err, wantErr) {
		t.Fatalf("Update returned (%q, %v), want empty ID and source error", id, err)
	}
	if q.Price() != 19.5 || !q.UpdatedAt().Equal(previousTime) {
		t.Fatal("failed rate lookup changed the previous quote")
	}
}
