package ap

import "time"

type BillStatus string

const (
	BillDraft    BillStatus = "draft"
	BillPosted   BillStatus = "posted"
	BillPaid     BillStatus = "paid"
	BillCanceled BillStatus = "canceled"
)

type BillLine struct {
	Item   string
	Amount float64
}

type Bill struct {
	BillID    string
	TenantID  string
	VendorID  string
	DocRef    string
	Period    string
	Lines     []BillLine
	Amount    float64
	Status    BillStatus
	CreatedAt time.Time
}
