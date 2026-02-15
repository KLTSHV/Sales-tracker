package domain

import "time"

type Item struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`         // income|expense
	AmountCents int64     `json:"amount_cents"` // > 0
	Amount      string    `json:"amount"`       // "120.50" (computed)
	Date        string    `json:"date"`         // YYYY-MM-DD
	Category    string    `json:"category"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}

type Analytics struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Type     string `json:"type,omitempty"`
	Category string `json:"category,omitempty"`

	Count       int64 `json:"count"`
	SumCents    int64 `json:"sum_cents"`
	AvgCents    int64 `json:"avg_cents"`
	MedianCents int64 `json:"median_cents"`
	P90Cents    int64 `json:"p90_cents"`

	Sum    string `json:"sum"`
	Avg    string `json:"avg"`
	Median string `json:"median"`
	P90    string `json:"p90"`
}

type ListFilter struct {
	From     string
	To       string
	Type     string
	Category string
	Sort     string // date|amount|category|type
	Order    string // asc|desc
	Limit    int
	Offset   int
}
