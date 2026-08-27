package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	ap "github.com/agambondan/design-pattern/internal/domain/ap"
	ar "github.com/agambondan/design-pattern/internal/domain/ar"
	payment "github.com/agambondan/design-pattern/internal/domain/payment"
	"gorm.io/gorm"
)

type periodLockModel struct {
	TenantID string `gorm:"primaryKey"`
	Period   string `gorm:"primaryKey"`
	LockedBy string
	LockedAt time.Time
}

type invoiceModel struct {
	TenantID   string `gorm:"primaryKey"`
	InvoiceID  string `gorm:"primaryKey"`
	CustomerID string
	DocRef     string
	Period     string
	Amount     float64
	Status     string
	LinesJSON  []byte
	CreatedAt  time.Time
}

type billModel struct {
	TenantID  string `gorm:"primaryKey"`
	BillID    string `gorm:"primaryKey"`
	VendorID  string
	DocRef    string
	Period    string
	Amount    float64
	Status    string
	LinesJSON []byte
	CreatedAt time.Time
}

type paymentModel struct {
	TenantID        string `gorm:"primaryKey"`
	PaymentID       string `gorm:"primaryKey"`
	DocRef          string
	Amount          float64
	AllocationsJSON []byte
	CreatedAt       time.Time
}

func (r *Repository) IsLocked(ctx context.Context, tenantID, period string) (bool, error) {
	var m periodLockModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND period = ?", tenantID, period).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *Repository) Lock(ctx context.Context, tenantID, period, lockedBy string) error {
	m := periodLockModel{TenantID: tenantID, Period: period, LockedBy: lockedBy, LockedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Create(&m).Error
}

func (r *Repository) SaveInvoice(ctx context.Context, inv ar.Invoice) error {
	lines, _ := json.Marshal(inv.Lines)
	m := invoiceModel{TenantID: inv.TenantID, InvoiceID: inv.InvoiceID, CustomerID: inv.CustomerID, DocRef: inv.DocRef, Period: inv.Period, Amount: inv.Amount, Status: string(inv.Status), LinesJSON: lines, CreatedAt: inv.CreatedAt}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) GetInvoiceByID(ctx context.Context, tenantID, invoiceID string) (ar.Invoice, error) {
	var m invoiceModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND invoice_id = ?", tenantID, invoiceID).Error; err != nil {
		return ar.Invoice{}, err
	}
	var lines []ar.InvoiceLine
	_ = json.Unmarshal(m.LinesJSON, &lines)
	return ar.Invoice{TenantID: tenantID, InvoiceID: invoiceID, CustomerID: m.CustomerID, DocRef: m.DocRef, Period: m.Period, Amount: m.Amount, Status: ar.InvoiceStatus(m.Status), Lines: lines, CreatedAt: m.CreatedAt}, nil
}

func (r *Repository) SaveBill(ctx context.Context, bill ap.Bill) error {
	lines, _ := json.Marshal(bill.Lines)
	m := billModel{TenantID: bill.TenantID, BillID: bill.BillID, VendorID: bill.VendorID, DocRef: bill.DocRef, Period: bill.Period, Amount: bill.Amount, Status: string(bill.Status), LinesJSON: lines, CreatedAt: bill.CreatedAt}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) GetBillByID(ctx context.Context, tenantID, billID string) (ap.Bill, error) {
	var m billModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND bill_id = ?", tenantID, billID).Error; err != nil {
		return ap.Bill{}, err
	}
	var lines []ap.BillLine
	_ = json.Unmarshal(m.LinesJSON, &lines)
	return ap.Bill{TenantID: tenantID, BillID: billID, VendorID: m.VendorID, DocRef: m.DocRef, Period: m.Period, Amount: m.Amount, Status: ap.BillStatus(m.Status), Lines: lines, CreatedAt: m.CreatedAt}, nil
}

func (r *Repository) SavePayment(ctx context.Context, pay payment.Payment) error {
	alloc, _ := json.Marshal(pay.Allocations)
	m := paymentModel{TenantID: pay.TenantID, PaymentID: pay.PaymentID, DocRef: pay.DocRef, Amount: pay.Amount, AllocationsJSON: alloc, CreatedAt: pay.CreatedAt}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) GetPaymentByID(ctx context.Context, tenantID, paymentID string) (payment.Payment, error) {
	var m paymentModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND payment_id = ?", tenantID, paymentID).Error; err != nil {
		return payment.Payment{}, err
	}
	var alloc []payment.Allocation
	_ = json.Unmarshal(m.AllocationsJSON, &alloc)
	return payment.Payment{TenantID: tenantID, PaymentID: paymentID, DocRef: m.DocRef, Amount: m.Amount, Allocations: alloc, CreatedAt: m.CreatedAt}, nil
}
