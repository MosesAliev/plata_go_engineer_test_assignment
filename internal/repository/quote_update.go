package repository

import (
	"database/sql"
	"plata_go_engineer_test_assignment/internal/domain"
)

type PostgresQuoteUpdateRepository struct {
	db *sql.DB
}

func NewostgresQuoteUpdateRepository(db *sql.DB) *PostgresQuoteUpdateRepository {
	return &PostgresQuoteUpdateRepository{
		db: db,
	}
}

func (p PostgresQuoteUpdateRepository) Update(q *domain.QuoteUpdate) string {
	return ""
}
