package repository

import (
	"context"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type QuoteUpdateRepository interface {
	Create(ctx context.Context, q *domain.QuoteUpdate) (string, error)
	GetPending(ctx context.Context) (*domain.QuoteUpdate, error)
	Update(ctx context.Context, q *domain.QuoteUpdate) error
	MarkFailed(ctx context.Context, id string) error
	GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (price float64, updatedAt time.Time, err error)
	GetLastQuote(ctx context.Context, code string) (float64, time.Time, error)
}
