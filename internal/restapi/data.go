package restapi

import "encoding/json"

type UpdateRequest struct {
	Code string `json:"code" binding:"required"`
}

type GetUpdateByIDRequest struct {
	ID string `json:"id" form:"id" binding:"required"`
}

type GetLastQuotationRequest struct {
	Code string `json:"code" form:"code" binding:"required"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type UpdateResponse struct {
	ID string `json:"id"`
}

type GetQuotationResponse struct {
	Price json.Number `json:"price"`
	Date  string      `json:"date"`
}
