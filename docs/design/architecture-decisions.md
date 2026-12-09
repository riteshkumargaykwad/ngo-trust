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
