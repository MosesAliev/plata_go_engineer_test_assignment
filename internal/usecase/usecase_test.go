package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type stubQuoteUpdater struct {
	update func(context.Context, *domain.QuoteUpdate) (string, error)
	byID   func(context.Context, *domain.QuoteUpdate) (float64, time.Time, error)
	latest func(context.Context, string) (float64, time.Time, error)
}

func (s stubQuoteUpdater) Update(ctx context.Context, q *domain.QuoteUpdate) (string, error) {
	return s.update(ctx, q)
}

func (s stubQuoteUpdater) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	return s.byID(ctx, q)
}

func (s stubQuoteUpdater) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	return s.latest(ctx, code)
}

func TestUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, code, wantCode, wantID string
		err                          error
	}{
		{"success", "USD/MXN", "USD/MXN", "42", nil},
		{"lowercase", "eur/mxn", "EUR/MXN", "42", nil},
		{"spaces", " EUR/USD ", "EUR/USD", "42", nil},
		{"service error", "USD/MXN", "USD/MXN", "", errors.New("enqueue failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			uc := NewUsecase(stubQuoteUpdater{update: func(gotCtx context.Context, q *domain.QuoteUpdate) (string, error) {
				if gotCtx != ctx || q.Code() != tc.wantCode || q.ID() != "" {
					t.Fatalf("unexpected update request: %+v", q)
				}
				return "42", tc.err
			}})
			id, err := uc.Update(ctx, tc.code)
			if id != tc.wantID || !errors.Is(err, tc.err) {
				t.Fatalf("got (%q, %v), want (%q, %v)", id, err, tc.wantID, tc.err)
			}
		})
	}
}

func TestGetUpdateByIdInvalid(t *testing.T) {
	uc := NewUsecase(stubQuoteUpdater{byID: func(context.Context, *domain.QuoteUpdate) (float64, time.Time, error) {
		t.Fatal("service called for invalid ID")
		return 0, time.Time{}, nil
	}})
	for _, id := range []string{"", "-1", "0", "abc", "9223372036854775808"} {
		price, date, err := uc.GetUpdateById(t.Context(), id)
		if !errors.Is(err, domain.ErrInvalidUpdateID) || price != 0 || !date.IsZero() {
			t.Errorf("ID %q: got (%v, %v, %v)", id, price, date, err)
		}
	}
}

func TestGetUpdateById(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{{"ready", nil}, {"pending", domain.ErrQuotePending}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			updatedAt := time.Unix(1700000000, 0).UTC()
			uc := NewUsecase(stubQuoteUpdater{byID: func(gotCtx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
				if gotCtx != ctx || q.ID() != "42" {
					t.Fatalf("unexpected lookup: %+v", q)
				}
				return 17.25, updatedAt, tc.err
			}})
			price, date, err := uc.GetUpdateById(ctx, "42")
			checkQuote(t, price, date, err, 17.25, updatedAt, tc.err)
		})
	}
}

func TestGetLastQuote(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{{"ready", nil}, {"service error", errors.New("lookup failed")}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			updatedAt := time.Unix(1700000000, 0).UTC()
			uc := NewUsecase(stubQuoteUpdater{latest: func(gotCtx context.Context, code string) (float64, time.Time, error) {
				if gotCtx != ctx || code != "USD/MXN" {
					t.Fatalf("unexpected lookup for %q", code)
				}
				return 19.5, updatedAt, tc.err
			}})
			price, date, err := uc.GetLastQuote(ctx, "USD/MXN")
			checkQuote(t, price, date, err, 19.5, updatedAt, tc.err)
		})
	}
}

func checkQuote(t *testing.T, price float64, date time.Time, err error, wantPrice float64, wantDate time.Time, wantErr error) {
	t.Helper()
	if wantErr != nil {
		wantPrice, wantDate = 0, time.Time{}
	}
	if price != wantPrice || !date.Equal(wantDate) || !errors.Is(err, wantErr) {
		t.Fatalf("got (%v, %v, %v), want (%v, %v, %v)", price, date, err, wantPrice, wantDate, wantErr)
	}
}
