# API Operations (GL Core)

Semua 22 RPC pada `PatternLabService` menggunakan contract yang sama:
- Request: `RunPatternRequest`
- Response: `RunPatternResponse`

## Request Fields
- `context`: metadata tenant/user/currency/correlation
- `draft`: data journal draft (untuk create/validate/post)
- `posting`: info posting/idempotency (`doc_ref`, `draft_id`, strategy)
- `trial_balance`: query trial balance
- `ledger_query`: query movement account
- `operation`: operasi eksplisit

## Supported `operation`
1. `create_draft`
2. `validate_draft`
3. `post_journal`
4. `trial_balance`
5. `ledger_query`

Jika `operation` kosong, server pakai mapping default berdasarkan pattern endpoint.

## REST Mirror
Contoh endpoint:
- `POST /v1/patternlabservice/runbuilder`
- `POST /v1/patternlabservice/runstrategy`

Body tetap `RunPatternRequest` JSON.

## Example: Trial Balance
```json
{
  "context": {"tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR"},
  "operation": "trial_balance",
  "trialBalance": {"period": "2026-02"}
}
```

## Example: Ledger Query
```json
{
  "context": {"tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR"},
  "operation": "ledger_query",
  "ledgerQuery": {"period": "2026-02", "accountCode": "1000"}
}
```
