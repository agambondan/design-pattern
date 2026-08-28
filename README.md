# Design Pattern Lab (22 GoF) - Hexagonal v2 + Fiber REST + gRPC

> Repo contoh edukasi untuk 22 design pattern (GoF minus Interpreter) dalam arsitektur hexagonal/clean-style scaffold v2 dari `fiber-grpc-gateway`.

## EN Summary

This repository demonstrates 22 classic design patterns in one service (`PatternLabService`) with:

- gRPC API + Fiber REST mirror
- Hexagonal-style ports/adapters (v2 layout)
- Runtime-switchable persistence/cache/audit:
    - PostgreSQL native SQL (`pgx` + `database/sql`)
    - PostgreSQL ORM (`GORM`)
    - Redis / in-memory / hybrid cache
    - SQLite audit store

---

## Fitur Utama (ID)

- 22 RPC + REST mirror otomatis (1 endpoint per pattern)
- Contract API sudah upgraded (breaking) ke typed accounting payload (`RunPatternRequest/RunPatternResponse`)
- Struktur v2: `internal/app` sebagai composition root
- Port per service: `internal/port/pattern_lab_service`
- Worker scaffold tersedia: `cmd/worker`
- Mode runtime via env:
    - `APP_DB_MODE=native|gorm`
    - `APP_CACHE_MODE=redis|inmem|hybrid`
    - `APP_AUDIT_MODE=sqlite|noop`

## 22 Pattern yang Dicontohkan

### Creational

1. Abstract Factory
2. Builder
3. Factory Method
4. Prototype
5. Singleton

### Structural

6. Adapter
7. Bridge
8. Composite
9. Decorator
10. Facade
11. Flyweight
12. Proxy

### Behavioral

13. Chain of Responsibility
14. Command
15. Iterator
16. Mediator
17. Memento
18. Observer
19. State
20. Strategy
21. Template Method
22. Visitor

> Implementasi sekarang bukan lagi placeholder string; pattern diterapkan komposit pada alur GL: draft -> validate -> post -> report.

---

## Struktur Folder (v2)

```text
.
├── api/
│   ├── proto/pattern_lab.proto
│   └── openapi/
├── cmd/
│   ├── api/
│   ├── grpc/
│   ├── gateway/
│   └── worker/
├── internal/
│   ├── app/
│   │   ├── container.go
│   │   ├── routes.go
│   │   └── routes_pattern_lab_service.go
│   ├── port/pattern_lab_service/
│   │   ├── inbound.go
│   │   └── outbound.go
│   ├── adapter/
│   │   ├── inbound/
│   │   │   ├── grpcserver/
│   │   │   └── httpfiber/
│   │   └── outbound/
│   │       └── grpcclient/
│   ├── adapters/outbound/
│   │   ├── postgresnative/
│   │   ├── postgresgorm/
│   │   ├── cache/{redis,inmem,hybrid}/
│   │   └── sqlite/
│   ├── service/usecase/
│   ├── domain/patterns/
│   └── worker/pattern_lab_service/
├── migrations/postgres/
├── deployments/
└── pkg/
```

> Catatan: repo ini sudah **v2-only**. Struktur legacy dihapus agar import graph tetap bersih.

---

## Konfigurasi Environment

Contoh variabel utama:

```bash
# server
GATEWAY_ADDR=:8080
GRPC_ADDR=:50051

# runtime mode
APP_DB_MODE=native        # native|gorm
APP_CACHE_MODE=hybrid     # redis|inmem|hybrid
APP_AUDIT_MODE=sqlite     # sqlite|noop

# postgres
POSTGRES_DSN=postgres://postgres:postgres@localhost:5432/pattern_lab?sslmode=disable

# redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_PREFIX=pattern-lab

# sqlite
SQLITE_DSN=file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)
```

---

## Menjalankan Project

### Local

```bash
make generate
go mod tidy
go test ./...

# start api (grpc + fiber gateway)
go run ./cmd/api
```

### Jalankan mode terpisah

```bash
go run ./cmd/grpc
go run ./cmd/gateway
go run ./cmd/worker
```

### Docker Compose (Postgres + Redis)

```bash
docker compose -f deployments/docker-compose.yml up -d
```

---

## Endpoint

- Health:
    - `GET /healthz`
    - `GET /readyz`
- OpenAPI:
    - `GET /openapi.json`
    - `GET /openapi.yaml`
- Pattern REST mirror:
    - `POST /v1/patternlabservice/<method>`
    - contoh: `POST /v1/patternlabservice/runbuilder`

> gRPC service: `patternlab.v1.PatternLabService`.

## Operation Contract

`RunPatternRequest.operation` menentukan behavior GL core:

- `create_draft`
- `validate_draft`
- `post_journal`
- `trial_balance`
- `ledger_query`
- `create_invoice`
- `create_bill`
- `apply_payment`
- `reverse_entry`
- `lock_period`
- `close_period`

Default mapping (jika `operation` kosong):

- Creational -> `create_draft`
- Structural -> `validate_draft`
- Behavioral (except visitor/iterator/template) -> `post_journal`
- `Visitor` -> `trial_balance`
- `Iterator`/`TemplateMethod` -> `ledger_query`

Contoh payload (post journal):

```json
{
    "context": {
        "tenantId": "tenant-a",
        "actorId": "user-1",
        "currency": "IDR",
        "correlationId": "req-123"
    },
    "operation": "post_journal",
    "draft": {
        "draftId": "DRAFT-000001",
        "docRef": "INV-001",
        "journalType": "general",
        "period": "2026-02",
        "lines": [
            { "accountCode": "1000", "debit": 100000 },
            { "accountCode": "4000", "credit": 100000 }
        ]
    },
    "posting": {
        "docRef": "INV-001",
        "draftId": "DRAFT-000001",
        "deferred": false,
        "strategy": "immediate"
    }
}
```

Contoh payload (AR/AP):

```json
{
    "context": {
        "tenantId": "tenant-a",
        "actorId": "user-1",
        "currency": "IDR"
    },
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

```json
{
    "context": {
        "tenantId": "tenant-a",
        "actorId": "user-1",
        "currency": "IDR"
    },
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

```json
{
    "context": {
        "tenantId": "tenant-a",
        "actorId": "user-1",
        "currency": "IDR"
    },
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

Worker flow:

- jika `posting.deferred=true` maka request akan di-enqueue ke worker topic `post_journal`.

Reversal:

- gunakan `operation=reverse_entry` dan isi `posting.docRef` yang ingin direverse.

Period lock:

- gunakan `operation=lock_period`/`close_period` dengan `period.period` dan `period.lockedBy`.

### cURL Examples

```bash
# create invoice (AR)
curl -s -X POST http://localhost:8080/v1/patternlabservice/runfacade \
  -H 'Content-Type: application/json' \
  -d '{"context":{"tenantId":"tenant-a","actorId":"user-1","currency":"IDR"},"operation":"create_invoice","invoice":{"invoiceId":"INV-001","customerId":"CUST-1","docRef":"INV-001","period":"2026-02","lines":[{"item":"Subscription","amount":1500000}]}}'

# create bill (AP)
curl -s -X POST http://localhost:8080/v1/patternlabservice/runfacade \
  -H 'Content-Type: application/json' \
  -d '{"context":{"tenantId":"tenant-a","actorId":"user-1","currency":"IDR"},"operation":"create_bill","bill":{"billId":"BILL-001","vendorId":"VEND-1","docRef":"BILL-001","period":"2026-02","lines":[{"item":"Hosting","amount":750000}]}}'

# apply payment
curl -s -X POST http://localhost:8080/v1/patternlabservice/runcommand \
  -H 'Content-Type: application/json' \
  -d '{"context":{"tenantId":"tenant-a","actorId":"user-1","currency":"IDR"},"operation":"apply_payment","payment":{"paymentId":"PAY-001","docRef":"PAY-001","amount":1500000,"allocations":[{"referenceType":"invoice","referenceId":"INV-001","amount":1500000}]}}'

# reverse entry
curl -s -X POST http://localhost:8080/v1/patternlabservice/runstate \
  -H 'Content-Type: application/json' \
  -d '{"context":{"tenantId":"tenant-a","actorId":"user-1","currency":"IDR"},"operation":"reverse_entry","posting":{"docRef":"INV-001"}}'

# deferred posting (enqueue to worker)
curl -s -X POST http://localhost:8080/v1/patternlabservice/runcommand \
  -H 'Content-Type: application/json' \
  -d '{"context":{"tenantId":"tenant-a","actorId":"user-1","currency":"IDR"},"operation":"post_journal","draft":{"draftId":"DRAFT-001","docRef":"INV-001","journalType":"general","period":"2026-02","lines":[{"accountCode":"1000","debit":100000},{"accountCode":"4000","credit":100000}]},"posting":{"docRef":"INV-001","draftId":"DRAFT-001","deferred":true,"strategy":"deferred"}}'
```

---

## Testing Guide

```bash
# all tests
go test ./...

# usecase only
go test ./internal/service/usecase -run PatternLab

# e2e parity grpc/rest
go test ./internal/e2e -run Parity
```

Integration optional env:

- `TEST_POSTGRES_DSN` for postgres adapter tests
- `TEST_REDIS_ADDR` for redis adapter tests

---

## Troubleshooting

1. `make generate` gagal `go_package`:
    - pastikan `api/proto/pattern_lab.proto` berisi `option go_package = "github.com/agambondan/design-pattern/pkg;pkg"`.
2. Mode runtime invalid:
    - cek `APP_DB_MODE`, `APP_CACHE_MODE`, `APP_AUDIT_MODE`, `APP_QUEUE_MODE` sesuai enum valid.
3. Redis down pada mode hybrid:
    - otomatis fallback ke in-memory cache.

---

## Migration to v2-only

- Legacy folder `internal/transport/*`, `internal/repository/*`, dan `internal/service/ports/*` tidak dipakai lagi.
- Import standar:
    - inbound: `internal/adapter/inbound/...`
    - outbound grpc client: `internal/adapter/outbound/grpcclient`
    - ports: `internal/port/pattern_lab_service`
- Entrypoint yang dipakai hanya:
    - `cmd/api` (grpc + gateway)
    - `cmd/grpc`
    - `cmd/gateway`
    - `cmd/worker`

---

## Roadmap

- Lihat detail roadmap accounting di `docs/accounting-roadmap.md`
