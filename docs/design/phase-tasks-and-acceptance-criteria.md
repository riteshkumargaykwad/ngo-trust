# Trust-NGO: Phase-wise Tasks & Acceptance Criteria

Each phase has: **Objective → Tasks (what will be done) → Acceptance Criteria (how we know it is done) → Deliverables → Demo.**
Task IDs (e.g., `P3-T4`) are used on the GitHub board. Acceptance criteria (AC) are written so each one can be checked as pass or fail.

Owners: **N** Nirbhay (backend lead), **C** Chaloba (backend), **K** Kshitij (frontend lead), **R** Ritesh (frontend, QA, docs). If I (the AI assistant) build code, the tasks marked 🤖 are the ones I can implement in the repo `f:\ngo trust\trust-ngo`.

---

## Global Definition of Done (applies to every task)
- [ ] Code reviewed (1 approval) and merged via PR into `develop`
- [ ] Unit or integration tests written and passing in CI
- [ ] Lint passes (`golangci-lint`, ESLint)
- [ ] Swagger/API docs updated (backend tasks)
- [ ] No secrets in the repo; `.env.example` updated if config changed
- [ ] Demonstrated on `develop`

---

## PHASE 1: Literature & Requirements (Weeks 1–2)

### Objective
Freeze the problem, scope and requirements so design can start without ambiguity.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P1-T1 | Study the 4 platforms (Milaap, Ketto, GiveIndia, Charity Navigator) and 4 papers, and fill a comparison matrix | R, K | `docs/reports/literature-matrix.md` |
| P1-T2 | Write the problem statement, objectives, scope and an out-of-scope list | N | `docs/srs/01-scope.md` |
| P1-T3 | Write functional requirements FR-x.y for modules M1–M8 | N, C | `docs/srs/02-functional.md` |
| P1-T4 | Write non-functional requirements (performance, security, usability, availability) | K | `docs/srs/03-nfr.md` |
| P1-T5 | Write about 40 user stories for Donor, NGO Admin and Platform Admin, with Given/When/Then criteria | R | GitHub issues |
| P1-T6 | Define the transparency score formula, weights and edge cases | N + guide | `docs/srs/04-score-spec.md` |
| P1-T7 | Draw the use case diagram and actor list | K | `docs/uml/use-case.drawio` |
| P1-T8 | Set up repo protections, branches, PR and issue templates, project board 🤖 (**already done**) | C | GitHub repo |
| P1-T9 | Review with the guide and apply feedback, then publish SRS v1.0 | All | Signed-off SRS |

### Acceptance Criteria
- AC1.1 The SRS has at least one numbered functional requirement for every module M1–M8 (none left blank).
- AC1.2 Every requirement has a unique ID and maps to at least one user story.
- AC1.3 The NFRs have measurable targets (for example, p95 read latency under 800 ms, upload limit 10 MB, password minimum 8 characters).
- AC1.4 The score spec gives a formula, weights summing to 100%, and a rule for NGOs with no data.
- AC1.5 The out-of-scope list explicitly names mobile app, live payment settlement, 80G integration and blockchain.
- AC1.6 About 40 user stories are on the board, each with acceptance criteria and a story-point estimate.
- AC1.7 The literature matrix covers all 8 sources and ends with the gap statement.
- AC1.8 The guide gives written or recorded approval of SRS v1.0.

### Deliverables
SRS v1.0 · literature matrix · user story backlog · score spec · repo and board.

---

## PHASE 2: System Design (Weeks 3–4)

### Objective
Complete the designs and a working skeleton so coding in Phase 3 needs no major decisions.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P2-T1 | ER and class diagram for the 17 entities | N | `docs/uml/er.drawio` |
| P2-T2 | State diagrams: NGO, Campaign, Milestone, Donation | C | `docs/uml/state-*.drawio` |
| P2-T3 | Component and deployment diagrams | N | `docs/uml/` |
| P2-T4 | Write the full initial SQL migration (tables, constraints, indexes, audit trigger) 🤖 | N | `backend/migrations/000001_init_schema.up/down.sql` |
| P2-T5 | OpenAPI 3 spec for all endpoints with the response envelope and error codes | C | `docs/api/openapi.yaml` |
| P2-T6 | Figma wireframes then hi-fi for 6 screens, with a design system | K, R | Figma file |
| P2-T7 | Fill `go.mod`, config loader, DB connection, response envelope and error utils, and a `/healthz` route 🤖 | N | `backend/internal/{config,database,views/responses,utils}` |
| P2-T8 | Vite, React and Tailwind setup, Axios client, base layouts and routing 🤖 | K | `frontend/` |
| P2-T9 | Docker Compose for api, web, postgres and mailpit, plus CI (lint, test, build) 🤖 | N | `docker-compose.yml`, `.github/workflows/ci.yml` |
| P2-T10 | Hello-world slice: React page → Gin → Postgres → back | All | Working demo |

### Acceptance Criteria
- AC2.1 `docker compose up` starts postgres, api and web with no manual steps, and `GET /healthz` returns 200 with DB status `ok`.
- AC2.2 Running the migration up then down then up on an empty DB succeeds with no errors.
- AC2.3 The schema enforces: `amount > 0` checks, a unique email, foreign keys, and an `audit_logs` trigger that rejects UPDATE and DELETE (verified by a SQL test).
- AC2.4 The OpenAPI file validates (no errors in Swagger Editor) and covers 100% of the endpoints in the plan.
- AC2.5 Every state diagram lists all allowed transitions, and illegal ones are explicitly marked.
- AC2.6 Figma has the 6 screens at 3 breakpoints (360, 768, 1280 px) and the guide approves them.
- AC2.7 CI runs on every PR and blocks merge on lint or test failure.
- AC2.8 The hello-world slice works from the browser to the DB with no CORS errors.

### Deliverables
UML set · schema v1 · OpenAPI v1 · Figma · running skeleton with CI.

---

## PHASE 3: Core Backend + UI Shell: Auth, NGO, Campaigns (Weeks 5–7)

### Objective
Working identity, NGO verification and campaign features, end to end.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P3-T1 | User and refresh-token models and repositories; register, login, refresh, logout, `/me` 🤖 | N | `models/user.go`, `services/auth_service.go`, `controllers/auth_controller.go` |
| P3-T2 | Security: bcrypt (cost 12), JWT access (15 min) plus refresh (7 days, rotated and hashed), lockout after 5 failed logins in 15 minutes 🤖 | N | `utils/jwt.go`, `utils/hash.go` |
| P3-T3 | Middleware: auth, RBAC, CORS, rate limit, request id, logger, recover, security headers 🤖 | N | `internal/middleware/` |
| P3-T4 | Storage provider interface with local and Cloudinary implementations; upload validation (MIME sniffing, 10 MB cap, SHA-256) 🤖 | C | `providers/storage/`, `utils/filetype.go` |
| P3-T5 | NGO registration with documents; admin pending list, approve and reject (reason required) 🤖 | C | `ngo_*`, `admin_ngo_controller.go` |
| P3-T6 | Categories seed; campaign CRUD, publish, listing with filters, search, sort and pagination 🤖 | N, C | `campaign_*` |
| P3-T7 | Basic audit logging helper (the hash chain comes in Phase 6) 🤖 | C | `services/audit_service.go` |
| P3-T8 | Frontend: Login, Register, NGO register, Home with search and filters, Campaign detail, Campaign create wizard, Admin NGO review | K, R | `views/pages/*` |
| P3-T9 | Auth context, token auto-refresh interceptor, `ProtectedRoute` by role | K | `context/AuthContext.jsx`, `routes/` |
| P3-T10 | Unit tests plus integration tests (Postgres testcontainer) plus the RBAC matrix test; Postman collection | R, C | `backend/tests/` |

### Acceptance Criteria
**Auth**
- AC3.1 Registering with a valid payload returns 201; a duplicate email returns 409; a weak password returns 422 with field errors.
- AC3.2 Login with a wrong password returns a generic 401 (it does not reveal whether the email exists); 5 failures in 15 minutes lock the account (429).
- AC3.3 An access token expires after 15 min; a refresh rotates the token, and reusing an old refresh token is rejected and revokes the session.
- AC3.4 Passwords are stored only as bcrypt hashes (verified in the DB).

**RBAC**
- AC3.5 The RBAC matrix test passes for every endpoint × role (donor, ngo_admin, platform_admin, anonymous), returning 200, 401 or 403 as defined.

**NGO**
- AC3.6 An NGO is created as `pending`, and only `platform_admin` can approve or reject.
- AC3.7 A rejection without a reason returns 422. Approve or reject writes an audit row.
- AC3.8 Uploads reject wrong MIME (even with a renamed extension) and files over 10 MB, and store a SHA-256.

**Campaigns**
- AC3.9 Only a verified NGO can create a campaign (an unverified NGO gets 403).
- AC3.10 The listing supports category, status and text search filters, sort by newest, ending soon and most funded, and pagination; the progress percent and days left are correct.
- AC3.11 The target cannot be set below the amount already raised.

**Frontend**
- AC3.12 Protected pages redirect to login when unauthenticated, and show 403 when the role is wrong.
- AC3.13 All forms show inline validation errors and loading states.

**Quality**
- AC3.14 Service-layer test coverage is at least 70%; CI is green; Swagger lists all Phase 3 endpoints.

### Demo
Register an NGO → admin approves → NGO creates and publishes a campaign → it shows on Home and is searchable.

---

## PHASE 4: Donation & Allocation (Weeks 8–9)

### Objective
Record money flow accurately and consistently, with receipts.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P4-T1 | `PaymentProvider` interface with Razorpay (test) and Mock implementations 🤖 | N | `providers/payment/` |
| P4-T2 | Create donation and order endpoint with campaign status, minimum amount and tier validation 🤖 | N | `donation_controller.go`, `donation_service.go` |
| P4-T3 | Verify-payment endpoint: signature check, then ONE DB transaction (donation success, `raised_amount` update, allocations, audit row, email outbox) 🤖 | N | `payment_service.go` |
| P4-T4 | Idempotent webhook with HMAC check; failed-payment handling 🤖 | N | `payment_controller.go` |
| P4-T5 | Receipt number generator (`TN-YYYY-000123`) and PDF receipt with a QR code 🤖 | C | `utils/receipt_no.go`, `views/pdf/receipt.go` |
| P4-T6 | Recurring donations: subscriptions and a cron job (semi-automated in the demo) 🤖 | C | `jobs/recurring_donations.go` |
| P4-T7 | Refund handling that reverses allocations; closed-campaign rule 🤖 | C | `donation_service.go` |
| P4-T8 | Frontend: donate widget (tiers, custom amount, anonymous), checkout, success and failure pages, My Donations | K, R | `DonateWidget.jsx`, `MyDonationsPage.jsx` |
| P4-T9 | Concurrency, idempotency and rollback tests | R | `backend/tests/integration/` |

### Acceptance Criteria
- AC4.1 A successful test payment sets the donation to `success`, increases the campaign `raised_amount` by exactly the amount, creates allocation rows that sum to the amount, and writes an audit row.
- AC4.2 Money uses `NUMERIC` in the DB and decimal in code, with no float arithmetic anywhere in the donation path.
- AC4.3 An invalid signature returns 400 and changes no state.
- AC4.4 A duplicate webhook for the same `payment_id` yields exactly one donation (idempotent).
- AC4.5 If any step in the transaction fails, everything rolls back (verified by fault injection).
- AC4.6 50 parallel donations to one campaign leave `raised_amount` equal to the exact sum of the donations.
- AC4.7 A donation to a closed, expired or draft campaign is rejected (409).
- AC4.8 A failed payment leaves the campaign unchanged and the donation `failed`.
- AC4.9 A PDF receipt downloads with the correct receipt no, donor, NGO, campaign, amount, date and QR code; the receipt email arrives in Mailpit.
- AC4.10 A refund reverses the campaign total and the allocations and writes an audit row.
- AC4.11 The progress bar on the campaign page updates after a donation without a manual refresh of data (on page reload or refetch).

### Demo
Donate with a test card → progress bar moves → receipt PDF and email → audit row visible in the DB.

---

## PHASE 5: Milestones, Expenses & Evidence (Weeks 10–11): the core differentiator

### Objective
Link every donation to milestones, expenses and verified proof, and release funds only after verification.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P5-T1 | Milestone CRUD with a budget check (sum ≤ campaign target) and the state machine `planned → in_progress → submitted → verified or rejected` 🤖 | N | `milestone_service.go` |
| P5-T2 | Expense CRUD with a running-total check (≤ milestone budget), enforced in the service AND in the DB 🤖 | C | `expense_service.go` |
| P5-T3 | Evidence upload (invoice, receipt, photo, report): MIME sniffing, size cap, SHA-256, duplicate-hash flagging 🤖 | C | `evidence_service.go` |
| P5-T4 | Submit rule: at least 1 expense and 1 evidence file 🤖 | N | `milestone_service.go` |
| P5-T5 | Admin verification: approve (allocations become `released`, donors notified, audit, score recalculated) and reject (reason required) 🤖 | N | `admin_milestone_controller.go` |
| P5-T6 | Trace endpoint: donation → allocations → milestone → expenses → evidence 🤖 | C | `trace_service.go`, `trace_controller.go` |
| P5-T7 | Frontend: milestone manager, expense and evidence form with drag-and-drop | K | `MilestoneManagerPage.jsx`, `ExpenseForm.jsx` |
| P5-T8 | Frontend: admin verification (expense table plus evidence viewer), public milestone timeline, donation trace page | R | `MilestoneVerifyPage.jsx`, `MilestoneTimeline.jsx`, `DonationTracePage.jsx` |
| P5-T9 | State transition, budget, upload and authorization tests | R | `backend/tests/` |

### Acceptance Criteria
- AC5.1 Only the transitions in the state diagram work; every illegal transition returns 409 (tested exhaustively with a table).
- AC5.2 The sum of milestone budgets cannot exceed the campaign target (422 on violation).
- AC5.3 An expense that would push the total above the milestone budget is rejected at both the service and DB layer.
- AC5.4 A milestone cannot be submitted without at least 1 expense and 1 evidence file.
- AC5.5 Allocations stay `reserved` until the milestone is `verified`; on verification they become `released` in one transaction. Funds are never released on submit.
- AC5.6 Only a `platform_admin` can verify or reject, and rejection requires a reason; the NGO is notified.
- AC5.7 An NGO cannot modify another NGO's milestones, expenses or evidence (403, tested).
- AC5.8 Evidence files are validated (MIME from bytes, size cap), hashed (SHA-256 stored), and the same hash reused on another expense is flagged.
- AC5.9 `GET /donations/:id/trace` returns the full chain for the donor's own donation, and 403 for someone else's.
- AC5.10 The public timeline shows milestone status and evidence thumbnails, and the donor can open the evidence.
- AC5.11 Every milestone, expense, evidence and verification action creates an audit row.

### Demo
Donate → NGO adds a milestone, expense and invoice → admin verifies → funds released → the donor opens the trace and sees all 5 steps.

---

## PHASE 6: Dashboards, Audit, Score, Reports, Notifications (Weeks 12–13)

### Objective
Make the transparency visible and tamper-evident.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P6-T1 | Audit hash chain (`row_hash = SHA256(prev_hash ‖ canonical_json)`), written in the same transaction; revoke UPDATE and DELETE for the app DB role 🤖 | N | `audit_service.go`, migration |
| P6-T2 | `GET /admin/audit/verify-chain` plus the audit viewer (filters, CSV export) 🤖 | N, R | `audit_controller.go`, `AuditLogPage.jsx` |
| P6-T3 | Transparency score service (5 components), event-driven plus a nightly cron, stored with a breakdown JSON 🤖 | C | `score_service.go`, `jobs/score_recalc.go` |
| P6-T4 | Reports: campaign expense PDF, completion report, CSV 🤖 | C | `report_service.go`, `views/pdf/` |
| P6-T5 | Email outbox worker with retries and exponential backoff; 7 HTML templates 🤖 | N | `jobs/email_worker.go`, `views/emails/` |
| P6-T6 | In-app notifications (bell with unread count) | N, R | `notification_*` |
| P6-T7 | Donor dashboard (KPIs, donut, line, bar charts, per-donation timeline) | K | `DonorDashboardPage.jsx`, `charts/` |
| P6-T8 | NGO dashboard (score breakdown and tips) and Admin dashboard | R | `NgoDashboardPage.jsx`, `AdminDashboardPage.jsx` |
| P6-T9 | UI polish: responsive layouts, skeletons, empty states, accessibility checks, 404 page | All | |
| P6-T10 | Tests: score fixtures, chain tamper test, report totals, Vitest component tests | R, C | |

### Acceptance Criteria
- AC6.1 Each audit row's `row_hash` equals `SHA256(prev_hash ‖ canonical_json)`; the first row uses a defined genesis hash.
- AC6.2 The application DB role cannot UPDATE or DELETE `audit_logs` (verified by an attempted query being denied).
- AC6.3 If a row is altered by a superuser, `verify-chain` reports the first broken row id; on untouched data it returns `valid: true`.
- AC6.4 The score is between 0 and 100, matches the spec formula on at least 5 fixture scenarios (including divide-by-zero and a new NGO with fewer than 2 milestones, which shows "New NGO"), and the breakdown JSON explains each component.
- AC6.5 The score updates within 1 minute of a milestone verification event.
- AC6.6 The expense report PDF totals equal the DB totals exactly (checked in a test); the CSV opens in Excel without errors.
- AC6.7 Emails are sent via the outbox; a failed send is retried up to 5 times with backoff; a permanent failure is recorded, not lost.
- AC6.8 Each of the 7 email types is triggered by its event and renders correctly in Mailpit.
- AC6.9 The donor dashboard KPIs (donated, allocated, spent, utilization %) match the DB values for the logged-in donor only.
- AC6.10 Charts render for both empty and populated data with no console errors.
- AC6.11 All pages work at 360, 768 and 1280 px; images have alt text, and key flows work with the keyboard alone.
- AC6.12 The audit viewer filters by actor, action, entity and date range, and exports the filtered result.

### Demo
The donor dashboard shows the live flow of a donation. The admin exports a report and verifies the audit chain. An NGO sees its score breakdown.

---

## PHASE 7: Testing, Security, Deployment, Documentation (Weeks 14–16)

### Objective
Deliver a stable, secure, deployed and well-documented system.

### Tasks
| ID | Task | Owner | Output |
|---|---|---|---|
| P7-T1 | Full integration suite and coverage report | N, C | `backend/tests/` |
| P7-T2 | Playwright E2E for 3 journeys (donor, NGO, admin) | R | `frontend/tests/e2e/` |
| P7-T3 | k6 load test (100 virtual users, 20 donating) | C | `scripts/loadtest.js` |
| P7-T4 | Security review against the OWASP checklist; fix findings; run `gitleaks`, `govulncheck`, `npm audit` | N, C | `docs/test-reports/security.md` |
| P7-T5 | Bug bash (1 day, all members), triage and fix | All | Issues closed |
| P7-T6 | Cross-browser and mobile pass (Chrome, Firefox, Edge) | K | Test report |
| P7-T7 | Multi-stage Dockerfiles; deploy API, DB, frontend and file storage to free tiers; CD workflow; migrations at deploy; backups; `/healthz` monitoring 🤖 (config files) | N | `deploy/`, `cd.yml` |
| P7-T8 | Seed realistic demo data (3 NGOs, 6 campaigns, milestones in different states) 🤖 | C | `database/seed.go` |
| P7-T9 | Docs: README, setup guide, user manual with screenshots, test report, final report, PPT, demo video | R, All | `docs/` |
| P7-T10 | Two full demo rehearsals plus a fallback plan (Mock payment provider, local Docker run) | All | Rehearsal notes |

### Acceptance Criteria
**Testing**
- AC7.1 All three Playwright journeys pass in CI.
- AC7.2 Backend service coverage is at least 70%, and every critical flow (auth, donate, milestone verify, audit chain) has an integration test.
- AC7.3 The load test shows p95 latency under 800 ms and zero errors, with data totals consistent afterward (no lost donations).

**Security**
- AC7.4 No open critical or high findings (OWASP checklist: access control, auth, injection, XSS, upload abuse, headers, secrets, dependencies).
- AC7.5 IDOR tests pass: one user cannot read or change another user's donations, NGO data or milestones by changing ids.
- AC7.6 `gitleaks` finds no secrets in the git history; all secrets come from environment variables.
- AC7.7 Security headers are present (HSTS, CSP, X-Content-Type-Options) and CORS allows only the configured origins.

**Deployment**
- AC7.8 The public HTTPS URL serves the app, `/healthz` returns OK, and a merge to `main` deploys automatically via CI/CD.
- AC7.9 Migrations apply automatically on deploy, and a DB backup restore is tested once.

**Documentation and demo**
- AC7.10 A new developer can run the project locally by following the README in 5 commands or fewer.
- AC7.11 The user manual covers all three roles with screenshots, and the Swagger docs are live.
- AC7.12 The demo (about 10 minutes) runs through the full chain from donation to verified proof without errors, twice in a row, and the fallback plan is documented.
- AC7.13 The final report, PPT, test report and demo video are submitted to the guide.

---

## Traceability: Phase vs Objective
| Project objective (from the review PDF) | Phases |
|---|---|
| Role-based web platform | 3 |
| Milestone-based tracking | 5 |
| Audit trail | 3 (basic), 6 (hash chain) |
| Categorized campaigns | 3 |
| Documented proof (invoices, receipts, photos) | 5 |
| Donor dashboard, charts, timeline | 6 |
| Email notifications, PDF receipts and reports | 4, 6 |
| Transparency score | 1 (spec), 6 (build) |
| Test donation processing and fund allocation | 4 |

## Phase Gate Checklist (use at every review)
1. All tasks of the phase are closed on the board.
2. Every AC of the phase is verified and ticked, with evidence (test output, screenshot or demo).
3. CI is green on `develop`; `develop` is merged to `main` and tagged (`v0.1.0` after Phase 1, and so on).
4. The demo is shown to the guide, and feedback is recorded as issues.
5. Risks and scope changes are updated in the plan.
