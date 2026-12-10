# ER Diagram: Trust-NGO

PostgreSQL 15+. Every table uses a UUID primary key (`gen_random_uuid()`) except `audit_logs` (bigserial, so the order is strictly monotonic).
Money is `NUMERIC(14,2)`. The SQL source of truth is [`backend/migrations/000001_init_schema.up.sql`](../../backend/migrations/000001_init_schema.up.sql).

```mermaid
erDiagram
  USERS ||--o{ REFRESH_TOKENS : has
  USERS ||--o{ PASSWORD_RESET_TOKENS : requests
  USERS ||--o{ NGOS : owns
  USERS ||--o{ DONATIONS : makes
  USERS ||--o{ SUBSCRIPTIONS : holds
  USERS ||--o{ NOTIFICATIONS : receives
  USERS ||--o{ AUDIT_LOGS : "acts in"
  NGOS ||--o{ NGO_DOCUMENTS : uploads
  NGOS ||--o{ CAMPAIGNS : hosts
  NGOS ||--o{ TRANSPARENCY_SCORES : "scored by"
  CATEGORIES ||--o{ CAMPAIGNS : classifies
  CAMPAIGNS ||--o{ DONATION_TIERS : offers
  CAMPAIGNS ||--o{ CAMPAIGN_UPDATES : posts
  CAMPAIGNS ||--o{ MILESTONES : plans
  CAMPAIGNS ||--o{ DONATIONS : receives
  CAMPAIGNS ||--o{ SUBSCRIPTIONS : "recurs to"
  CAMPAIGNS ||--o{ ALLOCATIONS : funds
  DONATION_TIERS ||--o{ DONATIONS : "chosen in"
  SUBSCRIPTIONS ||--o{ DONATIONS : generates
  DONATIONS ||--o{ ALLOCATIONS : "split into"
  MILESTONES ||--o{ ALLOCATIONS : reserves
  MILESTONES ||--o{ EXPENSES : records
  MILESTONES ||--o{ EVIDENCE : proves
  EXPENSES ||--o{ EVIDENCE : "backed by"

  USERS {
    uuid id PK
    text name
    text email UK
    text password_hash
    text role "donor | ngo_admin | platform_admin"
    bool is_active
    int failed_login_count
    timestamptz locked_until
  }
  NGOS {
    uuid id PK
    uuid owner_user_id FK
    text name
    text registration_no UK
    text status "pending | verified | rejected | suspended"
    text review_note
    uuid reviewed_by FK
    timestamptz verified_at
  }
  NGO_DOCUMENTS {
    uuid id PK
    uuid ngo_id FK
    text doc_type
    text file_url
    char sha256
    text mime
    bigint size_bytes "max 10 MB"
  }
  CATEGORIES {
    uuid id PK
    text name UK
    text slug UK
  }
  CAMPAIGNS {
    uuid id PK
    uuid ngo_id FK
    uuid category_id FK
    text title
    numeric target_amount "gt 0"
    numeric raised_amount "ge 0"
    date end_date
    text status "draft | active | completed | closed"
  }
  DONATION_TIERS {
    uuid id PK
    uuid campaign_id FK
    text label
    numeric amount
  }
  CAMPAIGN_UPDATES {
    uuid id PK
    uuid campaign_id FK
    uuid author_id FK
    text body
  }
  DONATIONS {
    uuid id PK
    uuid donor_id FK
    uuid campaign_id FK
    uuid tier_id FK
    uuid subscription_id FK
    numeric amount "gt 0"
    text type "one_time | recurring"
    text gateway_order_id
    text gateway_payment_id UK
    text status "initiated | success | failed | refunded"
    text receipt_no UK
    bool is_anonymous
  }
  SUBSCRIPTIONS {
    uuid id PK
    uuid donor_id FK
    uuid campaign_id FK
    numeric amount
    text status "active | paused | cancelled"
    timestamptz next_charge_at
  }
  MILESTONES {
    uuid id PK
    uuid campaign_id FK
    int seq
    text title
    numeric budget "gt 0"
    date due_date
    text status "planned | in_progress | submitted | verified | rejected"
    uuid verified_by FK
    int rejection_count
  }
  ALLOCATIONS {
    uuid id PK
    uuid donation_id FK
    uuid campaign_id FK
    uuid milestone_id FK
    numeric amount "gt 0"
    text status "reserved | released | reversed"
  }
  EXPENSES {
    uuid id PK
    uuid milestone_id FK
    numeric amount "gt 0"
    text vendor
    date spent_on
  }
  EVIDENCE {
    uuid id PK
    uuid milestone_id FK
    uuid expense_id FK
    text type "invoice | receipt | photo | report"
    char sha256
    text file_url
    bool is_duplicate_flag
  }
  AUDIT_LOGS {
    bigserial id PK
    uuid actor_id
    text action
    text entity_type
    text entity_id
    jsonb before_json
    jsonb after_json
    char prev_hash
    char row_hash
  }
  TRANSPARENCY_SCORES {
    uuid id PK
    uuid ngo_id FK
    smallint score "null = New NGO"
    jsonb breakdown_json
    timestamptz computed_at
  }
  NOTIFICATIONS {
    uuid id PK
    uuid user_id FK
    text type
    bool is_read
  }
  EMAIL_OUTBOX {
    uuid id PK
    text to_email
    text template
    jsonb payload
    text status "pending | sent | failed"
    int attempts
  }
```

`EMAIL_OUTBOX` has no foreign key on purpose. Messages must survive deletion of the related record.

## Integrity rules enforced in the database
| Rule | Mechanism |
|---|---|
| Amounts are positive | `CHECK (amount > 0)` on donations, allocations, expenses, tiers, milestones |
| Raised amount is not negative | `CHECK (raised_amount >= 0)` |
| Email is unique, case-insensitive | Unique index on `lower(email)` |
| Payment id is never reused | Partial unique index on `gateway_payment_id` |
| Receipt number is unique | `receipt_no` unique, generated from a sequence |
| Audit log is immutable | Triggers reject UPDATE, DELETE and TRUNCATE |
| Expenses stay within the milestone budget | Trigger locks the milestone row and compares the sum |
| Milestone budgets stay within the campaign target | Trigger locks the campaign row and compares the sum |
| Milestone status moves only along legal transitions | Trigger (see [state diagrams](state-diagrams.md)) |
| Only a verified NGO can create a campaign | Trigger on `campaigns` insert |
| File size limit | `CHECK (size_bytes <= 10485760)` |
| Search by campaign title is fast | Trigram GIN index |

## Index plan
`campaigns(status, category_id)` · `campaigns(ngo_id)` · `donations(donor_id, created_at DESC)` · `donations(campaign_id, status)` · `milestones(campaign_id, seq)` unique · `allocations(donation_id)`, `allocations(milestone_id)` · `expenses(milestone_id)` · `evidence(sha256)` · `audit_logs(entity_type, entity_id)` · `audit_logs(actor_id, created_at)` · `email_outbox(status, next_attempt_at)` · `notifications(user_id, is_read)`.

## Changes in migration 2 (Phase 3)
File: [`000002_phase3_auth_ngo_campaigns.up.sql`](../../backend/migrations/000002_phase3_auth_ngo_campaigns.up.sql)

| Change | Why |
|---|---|
| `users.last_failed_login_at` (new column) | The lockout rule is "5 failures inside a 15 minute window" (FR-1.6), so the time of the last failure is needed |
| Unique index `ngos_owner_uq` on `ngos(owner_user_id)` | An NGO admin registers one NGO (FR-2.1); the API maps a violation to HTTP 409 |
| Partial indexes on active campaigns (`published_at`, `end_date`) | The public list sorts by newest and by ending soon |

`ngo_documents.file_url` and `campaigns.cover_url` hold storage keys or URLs. Storage keys of private documents are never sent to clients.

## Changes in migration 3 (Phase 4)
File: [`000003_phase4_donations.up.sql`](../../backend/migrations/000003_phase4_donations.up.sql)

| Change | Why |
|---|---|
| Unique index `donations_gateway_order_uq` on `gateway_order_id` | A webhook finds its donation by order id, and an order can never be used for two donations |
| `donations.gateway_refund_id` (new column) | The gateway's id of the refund (FR-4.9) |
| `CHECK donations.amount <= 1000000` and the same on `subscriptions.amount` | The API limit (INR 10,00,000) is also enforced by the database |
| Index `donations_subscription_idx` | The recurring job and the donor's list look up a subscription's donations |
| Index `allocations_donation_status_idx` | A refund reverses the reserved allocations of one donation |
