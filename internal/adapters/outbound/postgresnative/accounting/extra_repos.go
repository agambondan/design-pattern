package accounting

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	ap "github.com/agambondan/design-pattern/internal/domain/ap"
	ar "github.com/agambondan/design-pattern/internal/domain/ar"
	payment "github.com/agambondan/design-pattern/internal/domain/payment"
)

func (r *Repository) IsLocked(ctx context.Context, tenantID, period string) (bool, error) {
	row := r.db.QueryRowContext(ctx, `SELECT locked_at FROM period_locks WHERE tenant_id=$1 AND period=$2`, tenantID, period)
	var ts time.Time
	if err := row.Scan(&ts); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *Repository) Lock(ctx context.Context, tenantID, period, lockedBy string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO period_locks(tenant_id,period,locked_by,locked_at)
VALUES($1,$2,$3,NOW()) ON CONFLICT(tenant_id,period) DO NOTHING`, tenantID, period, lockedBy)
	return err
}

func (r *Repository) SaveInvoice(ctx context.Context, inv ar.Invoice) error {
	lines, _ := json.Marshal(inv.Lines)
	_, err := r.db.ExecContext(ctx, `INSERT INTO invoices(tenant_id,invoice_id,customer_id,doc_ref,period,amount,status,lines_json,created_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT(tenant_id,invoice_id) DO UPDATE SET status=EXCLUDED.status, lines_json=EXCLUDED.lines_json, amount=EXCLUDED.amount`,
		inv.TenantID, inv.InvoiceID, inv.CustomerID, inv.DocRef, inv.Period, inv.Amount, string(inv.Status), lines, inv.CreatedAt)
	return err
}

func (r *Repository) GetInvoiceByID(ctx context.Context, tenantID, invoiceID string) (ar.Invoice, error) {
	row := r.db.QueryRowContext(ctx, `SELECT customer_id,doc_ref,period,amount,status,lines_json,created_at FROM invoices WHERE tenant_id=$1 AND invoice_id=$2`, tenantID, invoiceID)
	var inv ar.Invoice
	var linesRaw []byte
	var status string
	if err := row.Scan(&inv.CustomerID, &inv.DocRef, &inv.Period, &inv.Amount, &status, &linesRaw, &inv.CreatedAt); err != nil {
		return ar.Invoice{}, err
	}
	inv.TenantID = tenantID
	inv.InvoiceID = invoiceID
	inv.Status = ar.InvoiceStatus(status)
	_ = json.Unmarshal(linesRaw, &inv.Lines)
	return inv, nil
}

func (r *Repository) SaveBill(ctx context.Context, bill ap.Bill) error {
	lines, _ := json.Marshal(bill.Lines)
	_, err := r.db.ExecContext(ctx, `INSERT INTO bills(tenant_id,bill_id,vendor_id,doc_ref,period,amount,status,lines_json,created_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT(tenant_id,bill_id) DO UPDATE SET status=EXCLUDED.status, lines_json=EXCLUDED.lines_json, amount=EXCLUDED.amount`,
		bill.TenantID, bill.BillID, bill.VendorID, bill.DocRef, bill.Period, bill.Amount, string(bill.Status), lines, bill.CreatedAt)
	return err
}

func (r *Repository) GetBillByID(ctx context.Context, tenantID, billID string) (ap.Bill, error) {
	row := r.db.QueryRowContext(ctx, `SELECT vendor_id,doc_ref,period,amount,status,lines_json,created_at FROM bills WHERE tenant_id=$1 AND bill_id=$2`, tenantID, billID)
	var bill ap.Bill
	var linesRaw []byte
	var status string
	if err := row.Scan(&bill.VendorID, &bill.DocRef, &bill.Period, &bill.Amount, &status, &linesRaw, &bill.CreatedAt); err != nil {
		return ap.Bill{}, err
	}
	bill.TenantID = tenantID
	bill.BillID = billID
	bill.Status = ap.BillStatus(status)
	_ = json.Unmarshal(linesRaw, &bill.Lines)
	return bill, nil
}

func (r *Repository) SavePayment(ctx context.Context, pay payment.Payment) error {
	alloc, _ := json.Marshal(pay.Allocations)
	_, err := r.db.ExecContext(ctx, `INSERT INTO payments(tenant_id,payment_id,doc_ref,amount,allocations_json,created_at)
VALUES($1,$2,$3,$4,$5,$6)
ON CONFLICT(tenant_id,payment_id) DO UPDATE SET amount=EXCLUDED.amount, allocations_json=EXCLUDED.allocations_json`,
		pay.TenantID, pay.PaymentID, pay.DocRef, pay.Amount, alloc, pay.CreatedAt)
	return err
}

func (r *Repository) GetPaymentByID(ctx context.Context, tenantID, paymentID string) (payment.Payment, error) {
	row := r.db.QueryRowContext(ctx, `SELECT doc_ref,amount,allocations_json,created_at FROM payments WHERE tenant_id=$1 AND payment_id=$2`, tenantID, paymentID)
	var pay payment.Payment
	var allocRaw []byte
	if err := row.Scan(&pay.DocRef, &pay.Amount, &allocRaw, &pay.CreatedAt); err != nil {
		return payment.Payment{}, err
	}
	pay.TenantID = tenantID
	pay.PaymentID = paymentID
	_ = json.Unmarshal(allocRaw, &pay.Allocations)
	return pay, nil
}
