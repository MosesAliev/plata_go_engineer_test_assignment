package exchangerates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var currencyPair = regexp.MustCompile(`^([A-Z]{3})/([A-Z]{3})$`)

// ExchangeRate содержит цену единицы первой валюты, выраженную во второй валюте.
type ExchangeRate struct {
	Price     float64
	UpdatedAt time.Time
}

type ExchangeRatesClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewExchangeRatesClientFromEnv() (*ExchangeRatesClient, error) {
	return NewExchangeRatesClient(os.Getenv("EXCHANGERATES_API_KEY"))
}

func NewExchangeRatesClient(apiKey string) (*ExchangeRatesClient, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, errors.New("exchangeratesapi: API key is required")
	}

	return &ExchangeRatesClient{
		apiKey:  apiKey,
		baseURL: "https://api.exchangeratesapi.io",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			// При перенаправлении URL с ключом access_key может попасть в заголовок Referer.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Latest возвращает курс валютной пары (например, USD/MXN) и время обновления по данным поставщика.
func (c *ExchangeRatesClient) Latest(ctx context.Context, pair string) (ExchangeRate, error) {
	codes := currencyPair.FindStringSubmatch(strings.ToUpper(strings.TrimSpace(pair)))
	if codes == nil {
		return ExchangeRate{}, errors.New("exchangeratesapi: expected a currency pair such as EUR/MXN")
	}

	from, to := codes[1], codes[2]

	// EUR — базовая валюта по умолчанию, поэтому её курс запрашивать не нужно.
	symbols := from
	if from == "EUR" {
		symbols = to
	} else if to != "EUR" && to != from {
		symbols += "," + to
	}

	data, err := c.fetchLatest(ctx, symbols)
	if err != nil {
		return ExchangeRate{}, err
	}

	data.Rates[data.Base] = 1
	fromRate, toRate := data.Rates[from], data.Rates[to]
	if fromRate <= 0 || toRate <= 0 {
		return ExchangeRate{}, fmt.Errorf("exchangeratesapi: missing or invalid rate for %s/%s", from, to)
	}

	return ExchangeRate{Price: toRate / fromRate, UpdatedAt: time.Unix(data.Timestamp, 0).UTC()}, nil
}

type latestResponse struct {
	Success   bool               `json:"success"`
	Base      string             `json:"base"`
	Rates     map[string]float64 `json:"rates"`
	Timestamp int64              `json:"timestamp"`
	Error     struct {
		Code int `json:"code"`
	} `json:"error"`
}

func (c *ExchangeRatesClient) fetchLatest(ctx context.Context, symbols string) (*latestResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/latest", nil)
	if err != nil {
		return nil, fmt.Errorf("exchangeratesapi: build request: %w", err)
	}

	query := req.URL.Query()
	query.Set("access_key", c.apiKey)
	query.Set("symbols", symbols)
	req.URL.RawQuery = query.Encode()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, safeExchangeRatesError("request failed", err)
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exchangeratesapi: HTTP %d", resp.StatusCode)
	}

	var data latestResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&data); err != nil {
		return nil, safeExchangeRatesError("cannot decode latest rates", err)
	}

	if !data.Success {
		return nil, fmt.Errorf("exchangeratesapi: API error %d", data.Error.Code)
	}

	if data.Base == "" || data.Timestamp <= 0 || data.Rates == nil {
		return nil, errors.New("exchangeratesapi: incomplete latest rates response")
	}

	return &data, nil
}

// Сохраняем ошибку отмены запроса, не раскрывая его URL и текст ответа поставщика.
func safeExchangeRatesError(message string, err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	default:
		return errors.New("exchangeratesapi: " + message)
	}
}
