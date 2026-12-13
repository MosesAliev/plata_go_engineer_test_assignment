package restapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"plata_go_engineer_test_assignment/internal/domain"
	"plata_go_engineer_test_assignment/internal/usecase"
)

var pairPattern = regexp.MustCompile(`^[A-Z]{3}/[A-Z]{3}$`)

type Handlers struct {
	update func(context.Context, string) (string, error)
	byID   func(context.Context, string) (float64, time.Time, error)
	latest func(context.Context, string) (float64, time.Time, error)
}

func NewHandlers(uc *usecase.QuoteUseCase) *Handlers {
	return &Handlers{update: uc.Update, byID: uc.GetUpdateById, latest: uc.GetLastQuote}
}

func (h *Handlers) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "expected a JSON object with code"})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if !pairPattern.MatchString(code) {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "expected a currency pair such as EUR/MXN"})
		return
	}

	id, err := h.update(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "could not update quotation"})
		return
	}

	c.JSON(http.StatusAccepted, UpdateResponse{ID: id})
}

func (h *Handlers) GetUpdateByID(c *gin.Context) {
	var req GetUpdateByIDRequest
	if err := bindLookup(c, &req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "expected an update id"})
		return
	}

	price, date, err := h.byID(c.Request.Context(), req.ID)
	writeQuotation(c, price, date, err)
}

func (h *Handlers) GetLastQuote(c *gin.Context) {
	var req GetLastQuotationRequest
	if err := bindLookup(c, &req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "expected a currency pair code"})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if !pairPattern.MatchString(code) {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "expected a currency pair such as EUR/MXN"})
		return
	}

	price, date, err := h.latest(c.Request.Context(), code)
	writeQuotation(c, price, date, err)
}

func bindLookup(c *gin.Context, req any) error {
	if c.ContentType() == gin.MIMEJSON && c.Request.Body != nil && c.Request.ContentLength != 0 {
		return c.ShouldBindJSON(req)
	}

	return c.ShouldBindQuery(req)
}

func writeQuotation(c *gin.Context, price float64, date time.Time, err error) {
	switch {
	case errors.Is(err, domain.ErrQuotePending):
		c.JSON(http.StatusAccepted, StatusResponse{Status: "pending"})
	case errors.Is(err, domain.ErrQuoteFailed):
		c.JSON(http.StatusOK, StatusResponse{Status: "failed"})
	case errors.Is(err, usecase.ErrInvalidUpdateID):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "update id must be a positive integer"})
	case errors.Is(err, sql.ErrNoRows):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "quotation not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "could not load quotation"})
	default:
		c.JSON(http.StatusOK, GetQuotationResponse{
			Price: json.Number(strconv.FormatFloat(price, 'f', -1, 64)),
			Date:  date.UTC().Format(time.RFC3339Nano),
		})
	}
}
