package domain

import "errors"

var (
	ErrQuotePending    = errors.New("quotation pending")
	ErrQuoteFailed     = errors.New("quotation failed")
	ErrInvalidUpdateID = errors.New("update ID must be a positive integer")
)
