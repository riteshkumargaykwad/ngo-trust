# Architecture Decisions (ADR log)

| # | Decision | Reason | Consequence |
|---|---|---|---|
| ADR-1 | **Modular monolith** (one Go service) instead of microservices | Team of 4, 16 weeks, simple deployment | One deployable; modules separated by folders and layers |
| ADR-2 | **MVC plus service layer** | Clear roles for a student team; keeps rules out of handlers | See [mvc-architecture.md](mvc-architecture.md) |
| ADR-3 | **JWT access (15 min) plus rotating refresh token (7 days, stored hashed)** | Stateless API calls, revocable sessions | Refresh table with a token family for reuse detection |
| ADR-4 | **Providers behind interfaces** (payment, storage, mailer) | Mock in tests and demo; swap local and Cloudinary | `internal/providers/*` |
| ADR-5 | **Audit hash chain in the database**: `row_hash = SHA256(prev_hash ‖ row content)` | Tamper evidence without blockchain (blockchain is out of scope) | Phase 6 adds the hashing; Phase 2 already blocks UPDATE and DELETE |
| ADR-6 | **Email outbox table plus worker** | Reliable and retryable delivery | `email_outbox` table, `jobs/email_worker.go` |
| ADR-7 | **Money as `NUMERIC(14,2)`; `shopspring/decimal` in Go** | No floating point errors | Never use `float64` for amounts |
| ADR-8 | **UUID v4 primary keys** (except `audit_logs`) | Non-guessable ids, safe to expose | `gen_random_uuid()` defaults |
| ADR-9 | **Business rules enforced twice**: service layer and DB constraints or triggers | Defence in depth for money and state | Violations are mapped to clean API errors |
| ADR-10 | **Plain SQL migrations** (`golang-migrate`) | Reviewable schema, reproducible, supports triggers | Files in `backend/migrations`; GORM `AutoMigrate` is **not** used |
| ADR-11 | **One JSON envelope for all responses** | Frontend handles every call the same way | `{ success, data, meta, error }` |
| ADR-12 | **Tailwind design tokens as the single source of UI style** | UI consistency | Tokens match [ui-style-guide.md](ui-style-guide.md) |
| ADR-13 | **Access token in memory, refresh token in localStorage; refresh tokens rotate and reuse revokes the whole session** | A page script cannot read the short-lived access token from storage; a stolen refresh token stops working after the real user refreshes | A refresh in two browser tabs at the same moment can end the session (the user logs in again). The frontend shares one refresh request per tab |
| ADR-14 | **Business-rule tests run against a real PostgreSQL**, not mocks | Triggers, constraints and transactions are part of the rules; mocks would hide bugs | Backend tests need `DATABASE_URL`; they skip themselves without it. CI provides it; `scripts/test_backend.ps1` starts a throwaway database locally |
| ADR-15 | **Every state change writes its audit row in the same transaction** | An action can never succeed without its audit row (FR-7.1) | Services use `Transactor.Do`; a failing audit write rolls the action back |
| ADR-16 | **Every route declares its access rule in the route file, and a test lists them all (RBAC matrix)** | A new route cannot be left open by accident | Adding a route without an entry in `tests/integration/rbac_test.go` fails the build |
| ADR-17 | **File type is decided from the file's bytes, never from its name or header** | A renamed `.exe` must not be accepted (NFR-S4) | `utils.DetectUpload`; stored names are random |
| ADR-18 | **A donation counts only after the server verifies the gateway signature; the whole success step is one transaction** | The browser cannot be trusted to say "I paid". Status, receipt number, raised amount, allocations, audit row and receipt email commit together or not at all (AC4.1, AC4.5) | `DonationService.complete` locks the donation row (`FOR UPDATE`); a failing step rolls everything back and the donor can retry |
| ADR-19 | **Webhooks and verify share one idempotent code path** | Gateways repeat and reorder events, and the browser may call verify and the webhook at once. Locking the row and checking the payment id makes repeats no-ops (AC4.3) | A `failed` event after `success` is ignored; `captured` after `failed` recovers the donation |
| ADR-20 | **Raised amount changes only by an atomic `raised_amount = raised_amount + x`** | 50 parallel donations must add up exactly (AC4.6); a campaign edit must never overwrite a concurrent donation | `CampaignRepository.Save` omits `raised_amount`; only `AddRaised` changes it |
| ADR-21 | **Payment gateway behind an interface, with a built-in mock** | The project must run, be tested and be demonstrated without a gateway account; the same HMAC verification runs for both | `providers/payment`: Mock and Razorpay (test mode, plain `net/http`). The mock checkout route exists only when the mock is the configured gateway |
| ADR-22 | **Donations are split over open milestones by budget in whole paise (largest remainder)** | Allocations must add up to exactly the donation (FR-4.5) | `SplitDonation`; no milestone yet means one general-pool allocation |
| ADR-23 | **Emails are sent by an outbox worker with retries, never inside the request** | A mail outage must not fail a donation (ADR-6 completed) | `EmailService` claims rows with `FOR UPDATE SKIP LOCKED` and a 5-minute lease; backoff 1, 2, 4, 8 min; failed after 5 attempts |
| ADR-24 | **Monthly gifts are semi-automated: a job creates the order and emails a payment link** | Charging a saved card needs gateway mandates (out of scope); the link keeps the donor in control | `SubscriptionService.RunDue`; a conditional update of `next_charge_at` makes it one donation per cycle |
# API Conventions

## Base
- Base path `/api/v1`. Health check at `/healthz` (outside the version prefix).
- JSON only, UTF-8, ISO-8601 UTC timestamps, UUID ids.
- Money is sent as a **string** with 2 decimals (`"1250.00"`) to avoid float rounding in JavaScript.

## Response envelope
```json
// success
{ "success": true, "data": { }, "meta": { "page": 1, "limit": 20, "total": 134, "total_pages": 7 } }

// failure
{ "success": false, "error": { "code": "VALIDATION_FAILED", "message": "Please correct the highlighted fields.", "details": [ { "field": "email", "message": "must be a valid email" } ] } }
```
`meta` appears only on list endpoints.

## Error codes
| HTTP | Code | Meaning |
|---|---|---|
| 400 | `BAD_REQUEST` | Malformed JSON or signature mismatch |
| 401 | `UNAUTHENTICATED` | Missing, invalid or expired token |
| 403 | `FORBIDDEN` | Role or ownership does not allow it |
| 404 | `NOT_FOUND` | Resource does not exist (or is hidden) |
| 409 | `CONFLICT` | Duplicate, or an illegal state transition |
| 413 | `PAYLOAD_TOO_LARGE` | File above 10 MB |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | File content type not allowed |
| 422 | `VALIDATION_FAILED` | Field validation errors (see `details`) |
| 429 | `RATE_LIMITED` / `ACCOUNT_LOCKED` | Too many requests or failed logins |
| 500 | `INTERNAL_ERROR` | Unexpected error; the message never leaks internals |
| 503 | `UNAVAILABLE` | Dependency (database) is down |

## Lists
`?page=1&limit=20` (default 20, **max 50**), `?sort=field:asc|desc`, filters as plain query parameters.

## Auth
`Authorization: Bearer <access token>`. Public endpoints are marked in the OpenAPI file with `security: []`.

## Headers
Each response carries `X-Request-ID` (echoed if the client sends one). Security headers on every response: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, and a restrictive `Content-Security-Policy` for API responses.
