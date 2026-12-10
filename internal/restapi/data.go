package restapi

import "encoding/json"

type UpdateRequest struct {
	Code string `json:"code"`
}

type GetLastQuotationRequest struct {
	ID string `json:"id"`
}

type UpdateResponse struct {
	ID string `json:"id"`
}

type GetQuotationResponse struct {
	Price json.Number `json:"price"`
	Date  string      `json:"date"`
}
