package repository

import (
	"context"
	"database/sql"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type PostgresQuoteUpdateRepository struct {
	db *sql.DB
}

func NewPostgresQuoteUpdateRepository(db *sql.DB) *PostgresQuoteUpdateRepository {
	return &PostgresQuoteUpdateRepository{
		db: db,
	}
}

func (p PostgresQuoteUpdateRepository) Update(q *domain.QuoteUpdate) (string, error) {
	var id string
	if err := p.db.QueryRow(updateQuote, q.Code(), q.Price(), q.UpdatedAt()).Scan(&id); err != nil {
		return "", err
	}

	return id, nil
}

func (p *PostgresQuoteUpdateRepository) GetUpdateById(q *domain.QuoteUpdate) (float64, time.Time, error) {
	var price float64
	var updatedAt time.Time
	if err := p.db.QueryRow(getUpdateById, q.ID()).Scan(&price, &updatedAt); err != nil {
		return 0, time.Time{}, err
	}
	return price, updatedAt.UTC(), nil
}

func (p *PostgresQuoteUpdateRepository) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	var price float64
	var updatedAt time.Time
	err := p.db.QueryRowContext(ctx, getLastQuote, code).Scan(&price, &updatedAt)
	if err != nil {
		return 0, time.Time{}, err
	}
	return price, updatedAt.UTC(), err
}
