package service

import (
	"context"
	"strings"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/repository"
)

type QuoteUpdateService struct {
	repo  repository.QuoteUpdateRepository
	rates ExchangeRateSource
}

func NewQuoteUpdateService(repo repository.QuoteUpdateRepository, rates ExchangeRateSource) *QuoteUpdateService {
	return &QuoteUpdateService{repo: repo, rates: rates}
}

func (s QuoteUpdateService) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetLastQuote(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, err
}

func (s QuoteUpdateService) Update(ctx context.Context, q *domain.QuoteUpdate) (string, error) {
	rate, err := s.rates.Latest(ctx, q.Code())
	if err != nil {
		return "", err
	}

	q.ApplyRate(rate.Price, rate.UpdatedAt)
	id, err := s.repo.Update(q)
	if err != nil {
		return "", err
	}

	return id, nil
}

func (s QuoteUpdateService) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetUpdateById(q)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, err
}
