CREATE TABLE IF NOT EXISTS period_locks (
  tenant_id TEXT NOT NULL,
  period TEXT NOT NULL,
  locked_by TEXT NOT NULL,
  locked_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, period)
);

CREATE TABLE IF NOT EXISTS invoices (
  tenant_id TEXT NOT NULL,
  invoice_id TEXT NOT NULL,
  customer_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  period TEXT NOT NULL,
  amount DOUBLE PRECISION NOT NULL,
  status TEXT NOT NULL,
  lines_json JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, invoice_id)
);

CREATE TABLE IF NOT EXISTS bills (
  tenant_id TEXT NOT NULL,
  bill_id TEXT NOT NULL,
  vendor_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  period TEXT NOT NULL,
  amount DOUBLE PRECISION NOT NULL,
  status TEXT NOT NULL,
  lines_json JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, bill_id)
);

CREATE TABLE IF NOT EXISTS payments (
  tenant_id TEXT NOT NULL,
  payment_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  amount DOUBLE PRECISION NOT NULL,
  allocations_json JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, payment_id)
);
