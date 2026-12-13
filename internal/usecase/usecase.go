package usecase

import (
	"context"
	"strconv"
	"strings"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
)

type Usecase struct {
	quoteUpdater QuoteUpdater
}

func NewUsecase(s QuoteUpdater) *Usecase {
	return &Usecase{quoteUpdater: s}
}

func (uc *Usecase) Update(ctx context.Context, code string) (string, error) {
	id, err := uc.quoteUpdater.Update(ctx, domain.NewQuoteUpdate("", strings.ToUpper(strings.TrimSpace(code))))
	if err != nil {
		return "", err
	}

	return id, nil
}

func (uc *Usecase) GetUpdateById(ctx context.Context, id string) (float64, time.Time, error) {
	updateID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || updateID <= 0 {
		return 0, time.Time{}, domain.ErrInvalidUpdateID
	}

	price, updatedAt, err := uc.quoteUpdater.GetUpdateById(ctx, domain.NewQuoteUpdate(id, ""))
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}

func (uc *Usecase) GetLastQuote(ctx context.Context, code string) (float64, time.Time, error) {
	price, updatedAt, err := uc.quoteUpdater.GetLastQuote(ctx, code)
	if err != nil {
		return 0, time.Time{}, err
	}

	return price, updatedAt, nil
}
