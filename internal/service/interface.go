package service

import (
	"context"
	"plata_go_engineer_test_assignment/internal/exchangerates"
)

type ExchangeRateSource interface {
	Latest(ctx context.Context, pair string) (exchangerates.ExchangeRate, error)
}
