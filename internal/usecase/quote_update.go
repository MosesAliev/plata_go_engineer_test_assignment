package usecase

import (
	"context"
	"errors"
	"strconv"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/exchangerates"
	"plata_go_engineer_test_assignment/internal/postgres"
	"plata_go_engineer_test_assignment/internal/repository"
	"plata_go_engineer_test_assignment/internal/service"
)

var ErrInvalidUpdateID = errors.New("update ID must be a positive integer")

func GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	repo := repository.NewPostgresQuoteUpdateRepository(postgres.DB)
	service := service.NewQuoteUpdateService(repo, nil)
	price, updatedAt, err := service.GetLastQuote(ctx, code)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, err
}

func Update(ctx context.Context, code string) (string, error) {
	client, err := exchangerates.NewExchangeRatesClientFromEnv()
	if err != nil {
		return "", err
	}

	repo := repository.NewPostgresQuoteUpdateRepository(postgres.DB)
	service := service.NewQuoteUpdateService(repo, client)
	q := domain.NewQuoteUpdate("", code)
	id, err := service.Update(ctx, q)
	if err != nil {
		return "", err
	}

	return id, nil
}

func GetUpdateById(ctx context.Context, id string) (float64, time.Time, error) {
	updateID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || updateID <= 0 {
		return 0, time.Time{}, ErrInvalidUpdateID
	}

	repo := repository.NewPostgresQuoteUpdateRepository(postgres.DB)
	q := domain.NewQuoteUpdate(id, "")
	service := service.NewQuoteUpdateService(repo, nil)
	price, updatedAt, err := service.GetUpdateById(ctx, q)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, err
}
