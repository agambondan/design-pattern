package payment

import "time"

type Allocation struct {
	ReferenceType string
	ReferenceID   string
	Amount        float64
}

type Payment struct {
	PaymentID   string
	TenantID    string
	DocRef      string
	Amount      float64
	Allocations []Allocation
	CreatedAt   time.Time
}
