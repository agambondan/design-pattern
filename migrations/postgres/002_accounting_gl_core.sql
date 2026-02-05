CREATE TABLE IF NOT EXISTS accounts (
  tenant_id TEXT NOT NULL,
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  normal_balance TEXT NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  PRIMARY KEY (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS journal_drafts (
  tenant_id TEXT NOT NULL,
  draft_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  journal_type TEXT NOT NULL,
  period TEXT NOT NULL,
  status TEXT NOT NULL,
  lines_json JSONB NOT NULL,
  PRIMARY KEY (tenant_id, draft_id)
);

CREATE TABLE IF NOT EXISTS journal_entries (
  tenant_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  journal_no TEXT NOT NULL,
  period TEXT NOT NULL,
  posted_at TIMESTAMPTZ NOT NULL,
  lines_json JSONB NOT NULL,
  PRIMARY KEY (tenant_id, doc_ref)
);

CREATE TABLE IF NOT EXISTS ledger_balances (
  tenant_id TEXT NOT NULL,
  period TEXT NOT NULL,
  account_code TEXT NOT NULL,
  debit DOUBLE PRECISION NOT NULL DEFAULT 0,
  credit DOUBLE PRECISION NOT NULL DEFAULT 0,
  PRIMARY KEY (tenant_id, period, account_code)
);

CREATE TABLE IF NOT EXISTS posting_idempotency (
  tenant_id TEXT NOT NULL,
  doc_ref TEXT NOT NULL,
  journal_no TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (tenant_id, doc_ref)
);
