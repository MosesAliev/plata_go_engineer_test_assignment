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

func (p PostgresQuoteUpdateRepository) Create(ctx context.Context, q *domain.QuoteUpdate) (string, error) {
	var id string
	if err := p.db.QueryRowContext(ctx, createQuote, q.Code()).Scan(&id); err != nil {
		return "", err
	}

	return id, nil
}

func (p *PostgresQuoteUpdateRepository) GetPending(ctx context.Context) (*domain.QuoteUpdate, error) {
	var id, code string
	if err := p.db.QueryRowContext(ctx, nextPending).Scan(&id, &code); err != nil {
		return nil, err
	}
	return domain.NewQuoteUpdate(id, code), nil
}

func (p *PostgresQuoteUpdateRepository) Update(ctx context.Context, q *domain.QuoteUpdate) error {
	_, err := p.db.ExecContext(ctx, updateQuote, q.ID(), q.Price(), q.UpdatedAt())
	return err
}

func (p *PostgresQuoteUpdateRepository) MarkFailed(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, failQuote, id)
	return err
}

func (p *PostgresQuoteUpdateRepository) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	var status string
	var price sql.NullFloat64
	var updatedAt sql.NullTime
	if err := p.db.QueryRowContext(ctx, getUpdateById, q.ID()).Scan(&status, &price, &updatedAt); err != nil {
		return 0, time.Time{}, err
	}
	switch status {
	case "pending":
		return 0, time.Time{}, domain.ErrQuotePending
	case "failed":
		return 0, time.Time{}, domain.ErrQuoteFailed
	}
	return price.Float64, updatedAt.Time.UTC(), nil
}

func (p *PostgresQuoteUpdateRepository) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	var price sql.NullFloat64
	var updatedAt sql.NullTime
	err := p.db.QueryRowContext(ctx, getLastQuote, code).Scan(&price, &updatedAt)
	if err != nil {
		return 0, time.Time{}, err
	}
	return price.Float64, updatedAt.Time.UTC(), nil
}
