package ar

import "time"

type InvoiceStatus string

const (
	InvoiceDraft    InvoiceStatus = "draft"
	InvoicePosted   InvoiceStatus = "posted"
	InvoicePaid     InvoiceStatus = "paid"
	InvoiceCanceled InvoiceStatus = "canceled"
)

type InvoiceLine struct {
	Item   string
	Amount float64
}

type Invoice struct {
	InvoiceID  string
	TenantID   string
	CustomerID string
	DocRef     string
	Period     string
	Lines      []InvoiceLine
	Amount     float64
	Status     InvoiceStatus
	CreatedAt  time.Time
}
