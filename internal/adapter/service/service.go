package service

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type Service struct {
	repo   Repository
	rates  ExchangeRateSource
	wakeup chan struct{}
}

func NewService(repo Repository, rates ExchangeRateSource) *Service {
	return &Service{repo: repo, rates: rates, wakeup: make(chan struct{}, 1)}
}

// RunWorker обрабатывает все ожидающие заявки при запуске и после каждого сигнала.
// Для каждой базы данных запускайте только один фоновый обработчик.
func (s *Service) RunWorker(ctx context.Context) {
	for ctx.Err() == nil {
		q, err := s.repo.GetPending(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			select {
			case <-s.wakeup:
				continue
			case <-ctx.Done():
				return
			}
		}

		if err == nil {
			rate, fetchErr := s.rates.Latest(ctx, q.Code())
			if ctx.Err() != nil {
				return // Заявка останется в статусе pending до перезапуска.
			}
			if fetchErr != nil {
				log.Printf("quote %s: %v", q.ID(), fetchErr)
				err = s.repo.MarkFailed(ctx, q.ID())
			} else {
				q.ApplyRate(rate.Price, rate.UpdatedAt)
				err = s.repo.Update(ctx, q)
			}
		}

		if err != nil && ctx.Err() == nil {
			log.Printf("quote worker: %v", err)
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return
			}
		}
	}
}

func (s Service) Update(ctx context.Context, q *domain.QuoteUpdate) (string, error) {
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

func (s Service) GetUpdateById(ctx context.Context, q *domain.QuoteUpdate) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetUpdateById(ctx, q)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}

func (s Service) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	price, updatedAt, err := s.repo.GetLastQuote(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}
