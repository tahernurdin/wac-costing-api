# WAC Inventory & Costing API

A RESTful backend that tracks **purchase** and **sale** transactions and calculates the
cost of every sale using the **Weighted Average Cost (WAC)** method. Built with Go, Gin,
GORM and JWT authentication.

This is a focused costing ledger — not an e-commerce store. It records inventory movements
and reports the cost of goods sold; it does not model carts, orders, customers or payments.

---

## Table of contents
- [How WAC works](#how-wac-works)
- [Architecture](#architecture)
- [Setup](#setup)
- [Authentication](#authentication)
- [API reference](#api-reference)
- [Validation rules](#validation-rules)
- [Assumptions & design decisions](#assumptions--design-decisions)
- [Bonus features](#bonus-features)
- [Scaling & performance](#scaling--performance)
- [Testing](#testing)

---

## How WAC works

WAC values every sale at the *average* unit cost of everything on hand at that moment.

| Date       | Action            | On hand | Value (RM) | Avg cost (RM) |
|------------|-------------------|--------:|-----------:|--------------:|
| 2022-01-01 | Buy 150 @ 2.00    |     150 |     300.00 |       2.000000 |
| 2022-01-05 | Buy 10 @ 1.50     |     160 |     315.00 |       1.968750 |
| 2022-01-07 | Sell 5            |     155 |     305.16 |       1.968750 |

The sale's **cost of goods sold** = `1.968750 × 5 = 9.84` (the average is unchanged by a
sale). Value on hand drops by that cost: `315 − 9.84 = 305.16`.

> **Precision note:** the average is stored at high precision (6 dp, `DECIMAL(20,6)`) and
> only rounded to 2 dp for display. All money math uses
> [`shopspring/decimal`](https://github.com/shopspring/decimal) rather than floats, so the
> unrounded average is what actually accumulates across a chain of transactions — the same
> deliberate choice described in [Assumptions](#assumptions--design-decisions).

---

## Architecture

Clean, layered separation. A request flows:

```
Route (gin) → Handler → DTO (bind) → Service → Repository → Domain model
                                                  ↘ Response DTO (shaping + rounding)
```

| Layer | Responsibility | Key files |
|-------|----------------|------------|
| Router | Route wiring, auth/role middleware | [`internal/router/router.go`](internal/router/router.go) |
| Handlers | HTTP only; thin, one per resource | [`product_handler.go`](internal/handler/product_handler.go), [`purchase_handler.go`](internal/handler/purchase_handler.go), [`sale_handler.go`](internal/handler/sale_handler.go), [`auth_handler.go`](internal/handler/auth_handler.go) |
| Request DTOs | Payload binding (shape only) | [`internal/dto`](internal/dto) |
| Services | Orchestration & the WAC math | `TransactionService`, `WACLedgerService`, `ProductService`, `AuthService` in [`internal/service`](internal/service) |
| Repositories | Persistence boundary (interface + GORM impl) | [`internal/repository`](internal/repository) (interfaces), [`internal/repository/mysql`](internal/repository/mysql) (implementation) |
| Response DTOs | Output shaping + display rounding | [`transform.go`](internal/handler/transform.go) |
| Domain | GORM models + the per-row snapshot | [`internal/domain`](internal/domain) |

Services depend on **repository interfaces** (`internal/repository`), bound to the MySQL/GORM
implementations in [`cmd/server/main.go`](cmd/server/main.go). This inverts the persistence
dependency — the storage layer is swappable behind the interface.

The heart of the system is **`WACLedgerService.RecalculateFrom(ctx, db, productID, fromDate)`**
([`wac_ledger_service.go`](internal/service/wac_ledger_service.go)). Each transaction row stores
a *snapshot* of the inventory state right after it (`quantity_on_hand`, `value_on_hand`,
`wac_at_time`, and `calculated_cost` for sales). To (re)compute, the engine seeds from the
snapshot of the row just before `fromDate` (`SnapshotBefore`) and replays forward
(`ChainFrom`) — so it only ever touches the rows a change can actually affect.

---

## Setup

### Option A — Docker (recommended)

**Requirements:** Docker + Docker Compose.

The stack is a Go binary + MySQL 8. On startup the app connects to MySQL and runs any
pending migrations automatically (via `golang-migrate`, embedded from
[`migrations/`](migrations)) — there is no separate migrate step and no seed data.

```bash
docker compose up --build -d
```

The app is now reachable at **http://localhost:8080**. Ports, DB credentials and JWT
settings for the Docker stack are set directly in
[`docker-compose.yml`](docker-compose.yml) (not read from `.env`) — edit that file if you
need to change them.

Since there is no seeded user, register one before calling any other endpoint (see
[Authentication](#authentication)).

### Option B — Local Go

**Requirements:** Go (see the version pinned in [`go.mod`](go.mod)), and a reachable
MySQL 8 instance.

```bash
# 1. Environment
cp .env.example .env
# edit DB_HOST/DB_PORT/DB_NAME/DB_USER/DB_PASSWORD and JWT_SECRET as needed

# 2. Run (migrations apply automatically on startup)
make run                # or: go run ./cmd/server
```

The server listens on `APP_PORT` (default `8080`) — http://127.0.0.1:8080.

Other Makefile targets: `make build` (binary to `bin/server`), `make tidy` (`go mod tidy`),
`make test` (`go test ./...`).

---

## Authentication

> **Scope note:** as with the rest of this project, registration/login/logout/token
> management exist solely to simulate a realistic JWT-gated API around the costing
> endpoints. They carry no production-grade validation (e.g. `role` is not settable by the
> client — every registered user gets `role: "user"`).

JWT (Bearer). Register a user, log in, then send `Authorization: Bearer <token>` on every
costing endpoint.

```bash
curl -X POST http://localhost:8080/api/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Admin","email":"admin@example.com","password":"password"}'

curl -X POST http://localhost:8080/api/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"password"}'
```

```json
{ "access_token": "eyJ0eXAi...", "token_type": "bearer", "expires_in": 3600 }
```

`POST /api/logout` and `/api/refresh` revoke/rotate the token via an **in-process** JTI
blacklist ([`auth_service.go`](internal/service/auth_service.go)) — it lives in memory, so it
resets on restart and does not scale past a single instance. A production system would back
this with Redis or a DB table.

Two demo endpoints (`GET /api/admin-dashboard`, `GET /api/user-dashboard`) exist purely to
show the role middleware ([`internal/middleware/role.go`](internal/middleware/role.go)) working
— since registration always assigns `role: "user"`, reaching `admin-dashboard` requires
setting a user's `role` to `admin` directly in the database.

---

## API reference

All routes are prefixed with `/api`. Every endpoint except register/login requires a Bearer
token. List/collection responses are wrapped in a `data` key alongside pagination `meta`.

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/register` | Create a user |
| POST | `/login` | Obtain a JWT |
| POST | `/logout` | Invalidate the current token |
| POST | `/refresh` | Refresh the token |
| GET | `/me` | Current user |
| GET | `/products` | List products (paginated, filterable) |
| POST | `/products` | Create a product |
| GET | `/products/{id}` | Show a product |
| PATCH | `/products/{id}` | Update a product |
| DELETE | `/products/{id}` | Delete a product (409 if it has transactions) |
| GET | `/purchases` | List purchases (oldest first, paginated, filterable) |
| POST | `/purchases` | Record a purchase |
| PATCH | `/purchases/{id}` | Update a purchase *(bonus)* |
| DELETE | `/purchases/{id}` | Delete a purchase *(bonus)* |
| GET | `/sales` | List sales **with costing** (oldest first, paginated, filterable) |
| POST | `/sales` | Record a sale |
| PATCH | `/sales/{id}` | Update a sale *(bonus)* |
| DELETE | `/sales/{id}` | Delete a sale *(bonus)* |

### Listing, filtering & pagination

All three listing endpoints accept filters as query parameters. Page size defaults to **15**
and is capped at **100**; pass `page` to walk pages (out-of-range values are silently
clamped rather than rejected — see [Validation rules](#validation-rules)).

| Endpoint | Filters |
|----------|---------|
| `/products` | `search` (partial match on name or sku), `created_from`, `created_to` (`created_at` range, `Y-m-d`) |
| `/purchases`, `/sales` | `product_id`, `date_from`, `date_to` (ledger-date range, `Y-m-d`) |

```bash
curl "http://localhost:8080/api/purchases?product_id=1&date_from=2022-01-01&date_to=2022-01-31&per_page=20" \
  -H "Authorization: Bearer $TOKEN"
```

A paginated list carries `meta` alongside `data`:

```json
{
  "data": [ /* ... */ ],
  "meta": { "current_page": 1, "per_page": 15, "total": 42, "last_page": 3 }
}
```

### Record a purchase

```bash
curl -X POST http://localhost:8080/api/purchases \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"product_id":1,"date":"2022-01-01","quantity":"150","buying_price":"2.00"}'
```

```json
{
  "data": {
    "id": 1, "type": "purchase", "date": "2022-01-01", "product_id": 1,
    "product": { "id": 1, "name": "Widget", "sku": "WIDGET-001" },
    "quantity": "150.00", "buying_price": "2.00",
    "wac": "2.00", "quantity_on_hand": "150.00", "value_on_hand": "300.00"
  }
}
```

### Record a sale (returns costing)

```bash
curl -X POST http://localhost:8080/api/sales \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"product_id":1,"date":"2022-01-07","quantity":"5"}'
```

```json
{
  "data": {
    "id": 3, "type": "sale", "date": "2022-01-07", "product_id": 1,
    "product": { "id": 1, "name": "Widget", "sku": "WIDGET-001" },
    "quantity": "5.00",
    "wac": "1.97", "calculated_cost": "9.84",
    "quantity_on_hand": "155.00", "value_on_hand": "305.16"
  }
}
```

A sale carries no price of its own. `calculated_cost` is the cost of goods sold; `wac` is
the average unit cost applied.

### Error responses

`422 Unprocessable Entity` — a stateful domain rule was violated (duplicate ledger date or
an oversell):

```json
{
  "message": "Insufficient stock to record this sale.",
  "errors": { "quantity": ["Insufficient stock to record this sale."] }
}
```

Other codes: `401` (missing/invalid token), `404` (unknown id, or wrong-type id on a
purchase/sale endpoint), `409` (deleting a product that has transactions), `204` (successful
delete). See the [Validation rules](#validation-rules) note on `500`s from malformed or
non-existent input that Laravel's FormRequests used to catch as `422`.

---

## Validation rules

Requests are bound with Gin's `binding:"required"` tags
([`internal/dto`](internal/dto)), which check only that a field is present:

| Field | Enforced today |
|-------|-----------------|
| `product_id` | required; **existence is not pre-checked** — an unknown id surfaces as a foreign-key error (`500`), not a clean `422` |
| `date` | required string; parsed as `2006-01-02` — a malformed date currently surfaces as a `500` |
| `quantity` | required string; parsed as a decimal — no minimum, sign, or decimal-place limit is enforced at the request layer |
| `buying_price` | required string; parsed as a decimal — purchases only, same caveat as `quantity` |

This is lighter than the original Laravel FormRequests it was ported from (which validated
numeric shape, `≤ 2` decimals, `min` bounds, and `exists:products,id` before the request ever
reached a service). Porting that layer of input validation to Go — e.g. with
`go-playground/validator` custom rules — is the natural next step; it is not yet done.

Two **stateful** rules that don't depend on request shape *are* enforced, in the service /
ledger layer rather than at the boundary:

- **One live transaction per product per date.** Backed by a DB unique index
  (`uq_transactions_product_date_active`); a collision surfaces as `422` on `date`
  (`apperrors.DuplicateTransactionDate`). Soft-deleted rows (`deleted_at`) release their date
  for reuse via the virtual `active_flag` column.
- **No overselling.** A sale may not exceed quantity on hand at its date; enforced during WAC
  recalculation (`WACLedgerService.apply`) and surfaced as `422` on `quantity`
  (`apperrors.InsufficientStock`).

On update, only `date`, `quantity` and (for purchases) `buying_price` may change — product and
type are fixed for the life of a transaction (`TransactionService.Update` looks the row up by
`FindOfType`, scoped to the endpoint's type).

---

## Assumptions & design decisions

- **Independent costing service.** A sale transaction *is* the record of a sale; there is no
  order/checkout flow.
- **One transaction per product per date.** Each product is its own ledger, so two different
  products can both have a transaction on the same date.
- **Single-tenant.** Transactions are not scoped per user; authentication only gates access.
- **High precision internally, 2 dp on display.** `shopspring/decimal` throughout avoids
  binary-float drift; snapshot columns are `DECIMAL(20,6)`, responses round to 2 dp
  (`round2` in [`transform.go`](internal/handler/transform.go)).
- **A sale carries no price.** Its cost of goods sold is derived entirely from the WAC at its
  date, so the sale endpoint takes only product, date and quantity.
- **No overselling.** A sale (or a recalculation) that would push quantity on hand below
  zero is rejected with `422` and rolled back.
- **Purchases and sales share one engine behind separate HTTP surfaces.** `PurchaseHandler`
  and `SaleHandler` are thin and independent — each has its own request/response DTOs
  (`{Store,Update}{Purchase,Sale}Request`, `{Purchase,Sale}Response`), because a sale exposes
  `calculated_cost` and a purchase doesn't. But both delegate to the same
  `TransactionService`/`WACLedgerService`, parameterized by `domain.TransactionType` — the
  DB transaction, WAC recalculation and oversell rollback live once, not per type.
- **No seed data.** Unlike a typical demo app, there's no bundled test user or sample
  products; every environment starts empty and you register/create through the API.

---

## Bonus features

Both optional bonuses are implemented, and both reuse the single recalculation engine:

1. **Out-of-order inserts.** A transaction may be created with any date; `RecalculateFrom`
   recomputes the WAC snapshots of all later transactions efficiently (only the affected
   tail is replayed).
2. **Update / delete.** Existing transactions can be updated or deleted; downstream rows are
   recosted. If the change would cause a downstream sale to oversell, the whole operation
   rolls back (it runs inside a single `db.Transaction`).

---

## Scaling & performance

A backdated insert (or an update/delete) re-costs the transactions that follow it. The obvious
worry is "what if there are 100,000 rows — does every write recompute all of them?" It does not.

**The recompute is already bounded to the rows a change can actually affect:**

- **Per product.** `RecalculateFrom(ctx, db, productID, fromDate)` replays a *single*
  product's ledger, not the global table. Each product is an independent chain.
- **Only the affected tail.** It seeds from the snapshot of the row immediately before the
  edited date (`SnapshotBefore`) and replays forward (`ChainFrom`) — so editing near the end
  of a chain rewrites a handful of rows. The full-chain `O(n)` case only happens when you
  edit at the very *start* of one product's history.
- **Atomic and consistent.** The whole replay runs inside `db.Transaction(...)` with
  `FOR UPDATE` row locks (`gorm:query_option`), so a reader never sees half-recosted state
  and concurrent writers can't interleave.

**Where the cost actually is.** The WAC math is a cheap linear pass (a few `decimal` ops per
row). The dominant cost is the **writes**: `TransactionRepository.Save` currently issues one
`UPDATE` per row (called once per transaction in the replayed chain). At this project's scale
that's sub-second, so the engine runs **synchronously** — the right call for a costing ledger,
where reading back the correct cost immediately is the entire point.

**If a single product's chain grew into the hundreds of thousands**, the fix order would be:

1. **Batch the writes first.** Replace the per-row `Save()` loop in `RecalculateFrom` with one
   bulk upsert, turning N `UPDATE`s into one round trip. This keeps the operation synchronous
   and correct and removes the real bottleneck. *(Not implemented — it would be the first
   optimisation if profiling demanded it.)*
2. **Only then consider a queue.** Moving recompute to a background job does **not** reduce
   the work — it just hides the latency, at the cost of eventual consistency (a sale's cost is
   briefly unknown, needing a `pending` state and a job-status endpoint) and per-product job
   serialisation to stay correct. That trade isn't justified at this scale, so it is
   deliberately **not** built.

---

## Testing

```bash
make test        # go test ./...
```

There is no test suite yet — `internal/service/wac_ledger_service.go` is the highest-value
target for a first pass (it needs no database, only a fake `repository.TransactionRepository`,
mirroring how the WAC math was unit-tested with an in-memory repository double in the
Laravel version this was ported from).
