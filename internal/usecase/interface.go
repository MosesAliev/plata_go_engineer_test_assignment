package usecase

import (
	"context"
	"plata_go_engineer_test_assignment/internal/domain"
	"time"
)

type QuoteUpdater interface {
	Update(ctx context.Context, q *domain.QuoteUpdate) (string, error)
	GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error)
	GetLastQuote(ctx context.Context, code string) (float64, time.Time, error)
}
