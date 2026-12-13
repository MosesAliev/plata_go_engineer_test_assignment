package handlers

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

type StatusResponse struct {
	Status string `json:"status"`
}

type GetQuotationResponse struct {
	Price json.Number `json:"price"`
	Date  string      `json:"date"`
}

type GetLastQuotationResponse struct {
	Code string `json:"code" form:"code" binding:"required"`
}
