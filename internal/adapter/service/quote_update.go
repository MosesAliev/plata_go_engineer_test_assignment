package service

import (
	"context"
	"strings"
	"time"

	"plata_go_engineer_test_assignment/internal/adapter/repository"
	"plata_go_engineer_test_assignment/internal/domain"
)

type QuoteUpdateService struct {
	repo   repository.QuoteUpdateRepository
	rates  ExchangeRateSource
	wakeup chan struct{}
}

func NewQuoteUpdateService(repo repository.QuoteUpdateRepository, rates ExchangeRateSource) *QuoteUpdateService {
	return &QuoteUpdateService{repo: repo, rates: rates, wakeup: make(chan struct{}, 1)}
}

func (s QuoteUpdateService) Update(ctx context.Context, q *domain.QuoteUpdate) (string, error) {
	id, err := s.repo.Create(ctx, q)
	if err != nil {
		return "", err
	}

	select {
	case s.wakeup <- struct{}{}:
	default:
	}

	return id, nil
}

func (s QuoteUpdateService) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetUpdateById(ctx, q)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}

func (s QuoteUpdateService) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetLastQuote(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}
