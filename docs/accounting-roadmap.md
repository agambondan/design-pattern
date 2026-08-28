# Accounting Roadmap

## [PHASE-1][DONE] GL Core

- chart-of-accounts registry
- journal draft creation
- validation chain (balanced + account active)
- posting with idempotency by `tenant + doc_ref`
- trial balance snapshot
- ledger movement query
- 22 patterns applied as composite metadata in flow

## [PHASE-2][PLANNED] Operational Hardening

- AR lifecycle: invoice, receipt allocation, aging
- AP lifecycle: bill, payment, due-date control
- period locking and close process
- optimistic locking on draft/post
- deferred posting via worker queue command bus

## [PHASE-3][PLANNED] Advanced Accounting

- tax/withholding engine
- multi-currency revaluation and FX gain/loss
- reversal and adjusting entries workflow
- compliance/audit report packs
