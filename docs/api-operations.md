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
- `invoice`: payload invoice (AR)
- `bill`: payload bill (AP)
- `payment`: payload payment + allocation
- `period`: period lock/close payload

## Supported `operation`

1. `create_draft`
2. `validate_draft`
3. `post_journal`
4. `trial_balance`
5. `ledger_query`
6. `create_invoice`
7. `create_bill`
8. `apply_payment`
9. `reverse_entry`

Jika `operation` kosong, server pakai mapping default berdasarkan pattern endpoint.

## REST Mirror

Contoh endpoint:

- `POST /v1/patternlabservice/runbuilder`
- `POST /v1/patternlabservice/runstrategy`

Body tetap `RunPatternRequest` JSON.

## Example: Trial Balance

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "trial_balance",
    "trialBalance": { "period": "2026-02" }
}
```

## Example: Ledger Query

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "ledger_query",
    "ledgerQuery": { "period": "2026-02", "accountCode": "1000" }
}
```

## Example: Create Invoice (AR)

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "create_invoice",
    "invoice": {
        "invoiceId": "INV-001",
        "customerId": "CUST-1",
        "docRef": "INV-001",
        "period": "2026-02",
        "lines": [{ "item": "Subscription", "amount": 1500000 }],
        "taxAmount": 150000
    }
}
```

## Example: Apply Payment

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "apply_payment",
    "payment": {
        "paymentId": "PAY-001",
        "docRef": "PAY-001",
        "amount": 1500000,
        "withholdingAmount": 50000,
        "allocations": [
            {
                "referenceType": "invoice",
                "referenceId": "INV-001",
                "amount": 1500000
            }
        ]
    }
}
```

## Example: Create Bill

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "create_bill",
    "bill": {
        "billId": "BILL-001",
        "vendorId": "VEND-1",
        "docRef": "BILL-001",
        "period": "2026-02",
        "lines": [{ "item": "Hosting", "amount": 750000 }]
    }
}
```

## Example: Reverse Entry

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "reverse_entry",
    "posting": { "docRef": "INV-001" }
}
```

## Queue/Worker Notes

- Jika `posting.deferred=true`, request akan di-enqueue ke topic `post_journal` dan diproses `cmd/worker`.

## Example: Lock Period

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "lock_period",
    "period": { "period": "2026-02", "lockedBy": "u-1" }
}
```

## Example: Close Period

```json
{
    "context": { "tenantId": "tenant-a", "actorId": "u-1", "currency": "IDR" },
    "operation": "close_period",
    "period": { "period": "2026-02", "lockedBy": "u-1" }
}
```
