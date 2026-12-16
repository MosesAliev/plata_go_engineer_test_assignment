package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"plata_go_engineer_test_assignment/internal/domain"
)

func checkHandler(t *testing.T, handler gin.HandlerFunc, method, path, body string, status int, want any) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		c.Request.Header.Set("Content-Type", "application/json")
	}
	handler(c)
	if w.Code != status {
		t.Fatalf("got HTTP %d (%s), want %d", w.Code, w.Body.String(), status)
	}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var gotJSON, wantJSON map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(expected, &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("got %s, want %s", w.Body.String(), expected)
	}
}

func TestUpdate(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		err        error
		status     int
		want       any
	}{
		{"accepted", `{"code":" eur/mxn "}`, nil, 202, UpdateResponse{ID: "42"}},
		{"malformed JSON", `{`, nil, 400, ErrorResponse{Error: "expected a JSON object with code"}},
		{"invalid pair", `{"code":"EUR"}`, nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"unsupported currency", `{"code":"USD/RUB"}`, nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"same currency", `{"code":"USD/USD"}`, nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"service error", `{"code":"EUR/MXN"}`, errors.New("unavailable"), 500, ErrorResponse{Error: "could not update quotation"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Handlers{update: func(_ context.Context, code string) (string, error) {
				if tc.status == 400 || code != "EUR/MXN" {
					t.Fatalf("unexpected update(%q)", code)
				}
				return "42", tc.err
			}}
			checkHandler(t, h.Update, http.MethodPost, "/update", tc.body, tc.status, tc.want)
		})
	}
}

func TestGetUpdateByID(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		err      error
		status   int
		want     any
	}{
		{"ready", "42", nil, 200, GetQuotationResponse{Price: "17.25", Date: "1970-01-01T00:00:00Z"}},
		{"pending", "43", domain.ErrQuotePending, 202, StatusResponse{Status: "pending"}},
		{"failed", "44", domain.ErrQuoteFailed, 200, StatusResponse{Status: "failed"}},
		{"not found", "45", sql.ErrNoRows, 404, ErrorResponse{Error: "quotation not found"}},
		{"invalid id", "invalid", domain.ErrInvalidUpdateID, 400, ErrorResponse{Error: "update id must be a positive integer"}},
		{"missing id", "", nil, 400, ErrorResponse{Error: "expected an update id"}},
		{"service error", "46", errors.New("unavailable"), 500, ErrorResponse{Error: "could not load quotation"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Handlers{byID: func(_ context.Context, id string) (float64, time.Time, error) {
				if tc.id == "" || id != tc.id {
					t.Fatalf("unexpected byID(%q)", id)
				}
				return 17.25, time.Unix(0, 0), tc.err
			}}
			checkHandler(t, h.GetUpdateByID, http.MethodGet, "/get_update_by_id?id="+tc.id, "", tc.status, tc.want)
		})
	}
}

func TestGetLastQuote(t *testing.T) {
	for _, tc := range []struct {
		name, query, body string
		err               error
		status            int
		want              any
	}{
		{"ready", "", `{"code":"eur/mxn"}`, nil, 200, GetQuotationResponse{Price: "17.25", Date: "1970-01-01T00:00:00Z"}},
		{"invalid pair", "?code=EUR", "", nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"unsupported currency", "?code=GBP/EUR", "", nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"same currency", "?code=MXN/MXN", "", nil, 400, ErrorResponse{Error: "unsupported currency pair"}},
		{"not found", "?code=EUR/MXN", "", sql.ErrNoRows, 404, ErrorResponse{Error: "quotation not found"}},
		{"service error", "?code=EUR/MXN", "", errors.New("unavailable"), 500, ErrorResponse{Error: "could not load quotation"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := Handlers{latest: func(_ context.Context, code string) (float64, time.Time, error) {
				if tc.status == 400 || code != "EUR/MXN" {
					t.Fatalf("unexpected latest(%q)", code)
				}
				return 17.25, time.Unix(0, 0), tc.err
			}}
			checkHandler(t, h.GetLastQuote, http.MethodGet, "/get_last_quote"+tc.query, tc.body, tc.status, tc.want)
		})
	}
}
