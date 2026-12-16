package exchangerates

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testAPIKey = "test+key&v=1"

func testRatesClient(t *testing.T, handler http.HandlerFunc) *ExchangeRatesClient {
	t.Helper()
	t.Setenv("EXCHANGERATES_API_KEY", testAPIKey)
	client, err := NewExchangeRatesClientFromEnv()
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	client.baseURL = srv.URL
	client.httpClient.Transport = srv.Client().Transport
	return client
}

func TestLatest(t *testing.T) {
	for _, tc := range []struct {
		pair  string
		price float64
	}{
		{"USD/EUR", 0.8},
		{"USD/MXN", 16},
		{"EUR/USD", 1.25},
		{"EUR/MXN", 20},
		{"MXN/USD", 0.0625},
		{"MXN/EUR", 0.05},
	} {
		t.Run(tc.pair, func(t *testing.T) {
			client := testRatesClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v1/latest" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}

				q := r.URL.Query()
				if q.Get("access_key") != testAPIKey {
					t.Error("request did not include the configured API key")
				}

				if q.Get("symbols") != "USD,MXN" || q.Has("base") {
					t.Errorf("expected USD,MXN and default base, got %q and %q", q.Get("symbols"), q.Get("base"))
				}

				io.WriteString(w, `{"success":true,"base":"EUR","timestamp":1700000000,"rates":{"USD":1.25,"MXN":20}}`)
			})
			rate, err := client.Latest(t.Context(), tc.pair)
			if err != nil {
				t.Fatal(err)
			}

			if rate.Price != tc.price || rate.UpdatedAt.Unix() != 1700000000 {
				t.Errorf("unexpected quote for %s: %+v", tc.pair, rate)
			}
		})
	}
}

func TestLatestErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"invalid key", 200, `{"success":false,"error":{"code":101,"info":"invalid access_key=` + testAPIKey + `"}}`, "101"},
		{"quota exceeded", 429, testAPIKey, "429"},
		{"unexpected base", 200, `{"success":true,"base":"USD","timestamp":1700000000,"rates":{"MXN":20}}`, "unexpected base"},
		{"missing currency", 200, `{"success":true,"base":"EUR","timestamp":1700000000,"rates":{"USD":1.25}}`, "USD/MXN"},
		{"malformed JSON", 200, "not JSON", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testRatesClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			})
			_, err := client.Latest(t.Context(), "USD/MXN")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
			if strings.Contains(err.Error(), testAPIKey) || strings.Contains(err.Error(), "access_key=") {
				t.Error("error exposed the API key")
			}
		})
	}
}

func TestMissingAPIKey(t *testing.T) {
	t.Setenv("EXCHANGERATES_API_KEY", "  ")
	if _, err := NewExchangeRatesClientFromEnv(); err == nil {
		t.Fatal("expected an error for an empty API key")
	}
}

func TestLatestCanceled(t *testing.T) {
	client := testRatesClient(t, func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected request with a canceled context")
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := client.Latest(ctx, "EUR/MXN")
	if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "access_key=") {
		t.Errorf("expected cancellation without a URL, got %v", err)
	}
}
