package repository

import (
	"context"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type QuoteUpdateRepository interface {
	Update(q *domain.QuoteUpdate) (string, error)
	GetUpdateById(q *domain.QuoteUpdate) (price float64, updatedAt time.Time, err error)
	GetLastQuote(ctx context.Context, code string) (float64, time.Time, error)
}
