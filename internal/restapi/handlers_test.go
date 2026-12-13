package restapi

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/usecase"
)

func TestQuotationRoutes(t *testing.T) {
	h := NewHandlers(usecase.NewQuoteUseCase(nil))
	h.update = func(_ context.Context, code string) (string, error) {
		if code != "EUR/MXN" {
			t.Fatalf("unexpected pair %q", code)
		}

		return "42", nil
	}

	h.latest = func(_ context.Context, code string) (float64, time.Time, error) {
		if code != "EUR/MXN" {
			return 0, time.Time{}, sql.ErrNoRows
		}

		return 17.25, time.Unix(0, 0), nil
	}

	lookup := h.byID
	h.byID = func(ctx context.Context, id string) (float64, time.Time, error) {
		switch id {
		case "43":
			return 0, time.Time{}, domain.ErrQuotePending
		case "44":
			return 0, time.Time{}, domain.ErrQuoteFailed
		case "45":
			return 0, time.Time{}, sql.ErrNoRows
		}
		if id == "42" {
			return 17.25, time.Unix(0, 0), nil
		}

		if id != "invalid" {
			t.Fatalf("unexpected id %q", id)
		}

		return lookup(ctx, id) // validation returns before accessing PostgreSQL
	}

	r := SetupRouter(h)
	const quote = `{"price":17.25,"date":"1970-01-01T00:00:00Z"}`
	for _, tc := range []struct {
		method, path, body string
		status             int
		response           string
	}{
		{"POST", "/update", `{"code":"eur/mxn"}`, 202, `{"id":"42"}`},
		{"POST", "/update", `{`, 400, ""},
		{"GET", "/get_update_by_id?id=42", "", 200, quote},
		{"GET", "/get_update_by_id?id=43", "", 202, `{"status":"pending"}`},
		{"GET", "/get_update_by_id?id=44", "", 200, `{"status":"failed"}`},
		{"GET", "/get_update_by_id?id=45", "", 404, ""},
		{"GET", "/get_update_by_id?id=invalid", "", 400, ""},
		{"GET", "/get_last_quote", `{"code":"EUR/MXN"}`, 200, quote},
		{"GET", "/get_last_quote?code=USD/MXN", "", 404, ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.status || (tc.response != "" && w.Body.String() != tc.response) {
			t.Errorf("%s %s: got %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}
