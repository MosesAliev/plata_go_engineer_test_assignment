package restapi

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestQuotationRoutes(t *testing.T) {
	h := NewHandlers()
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
		if id == "42" {
			return 17.25, time.Unix(0, 0), nil
		}

		if id != "invalid" {
			t.Fatalf("unexpected id %q", id)
		}

		return lookup(ctx, id) // validation returns before accessing PostgreSQL
	}

	r := gin.New()
	r.POST("/update", h.Update)
	r.GET("/get_update_by_id", h.GetUpdateByID)
	r.GET("/get_last_quote", h.GetLastQuote)
	const quote = `{"price":17.25,"date":"1970-01-01T00:00:00Z"}`
	for _, tc := range []struct {
		method, path, body string
		status             int
		response           string
	}{
		{"POST", "/update", `{"code":"eur/mxn"}`, 200, `{"id":"42"}`},
		{"POST", "/update", `{`, 400, ""},
		{"GET", "/get_update_by_id?id=42", "", 200, quote},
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
