package domain

import "errors"

var (
	ErrQuotePending = errors.New("quotation pending")
	ErrQuoteFailed  = errors.New("quotation failed")
)
