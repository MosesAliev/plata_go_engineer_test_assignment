package domain

import "time"

type QuoteUpdate struct {
	id        string
	code      string
	price     float64
	updatedAt time.Time
}

func NewQuoteUpdate(id, code string) *QuoteUpdate {
	return &QuoteUpdate{
		id:   id,
		code: code,
	}
}

func (q *QuoteUpdate) ID() string {
	return q.id
}

func (q *QuoteUpdate) Code() string {
	return q.code
}

func (q *QuoteUpdate) Price() float64 {
	return q.price
}

func (q *QuoteUpdate) UpdatedAt() time.Time {
	return q.updatedAt
}

func (q *QuoteUpdate) ApplyRate(price float64, updatedAt time.Time) {
	q.price = price
	q.updatedAt = updatedAt
}
