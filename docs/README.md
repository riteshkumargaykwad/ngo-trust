# Documentation Index

## Phase 1: Requirements (SRS v1.0-draft)
| Doc | Purpose |
|---|---|
| [srs/01-scope.md](srs/01-scope.md) | Problem, objectives, scope, out-of-scope, assumptions |
| [srs/02-functional.md](srs/02-functional.md) | 66 functional requirements across modules M1–M8 |
| [srs/03-nfr.md](srs/03-nfr.md) | 27 non-functional requirements with measurable targets |
| [srs/04-score-spec.md](srs/04-score-spec.md) | Transparency score formula, edge cases and fixtures |
| [srs/05-user-stories.md](srs/05-user-stories.md) | 49 user stories with Given/When/Then criteria |
| [srs/06-traceability.md](srs/06-traceability.md) | Generated requirement-to-story matrix |
| [srs/user-stories.csv](srs/user-stories.csv) | Importable backlog (GitHub Projects / Jira) |
| [reports/literature-matrix.md](reports/literature-matrix.md) | Platforms, papers, gaps |
| [uml/use-case.md](uml/use-case.md) | Actors and use case diagram |

## Design
| Doc | Purpose |
|---|---|
| [design/mvc-architecture.md](design/mvc-architecture.md) | MVC layout and dependency rules |
| [design/ui-style-guide.md](design/ui-style-guide.md) | Tokens and components that keep the UI consistent |
| [design/phase-tasks-and-acceptance-criteria.md](design/phase-tasks-and-acceptance-criteria.md) | Tasks and acceptance criteria for all phases |

## Phase 2: System design
| Doc | Purpose |
|---|---|
| [uml/er.md](uml/er.md) | ER diagram of the 19 tables, integrity rules, index plan |
| [uml/state-diagrams.md](uml/state-diagrams.md) | NGO, campaign, milestone, donation and allocation state machines |
| [uml/component-deployment.md](uml/component-deployment.md) | Component diagram and the dev and production deployment diagrams |
| [api/openapi.yaml](api/openapi.yaml) | OpenAPI 3 spec: 66 endpoints |
| [design/architecture-decisions.md](design/architecture-decisions.md) | Decision log (ADR) and API conventions |
| [design/wireframes.md](design/wireframes.md) | Wireframes of the 6 core screens at 3 breakpoints |
| [test-reports/phase-2.md](test-reports/phase-2.md) | Phase 2 results, evidence and open items |

Code delivered in Phase 2: SQL migration ackend/migrations/000001_init_schema.*, Go API core (config, database, middleware, response envelope, /healthz, GET /api/v1/categories), React shell with the design system page (/design), Docker Compose and CI.
## Phase 3: Auth, NGO verification, campaigns
| Doc | Purpose |
|---|---|
| [test-reports/phase-3.md](test-reports/phase-3.md) | Results, evidence per acceptance criterion, bugs found, what is not verified |
| [design/architecture-decisions.md](design/architecture-decisions.md) | ADR-13 to ADR-17: token storage, database-backed tests, audit in the same transaction, RBAC matrix, content-based file types |
| [uml/er.md](uml/er.md) | Migration 2 changes |

Code delivered in Phase 3: register, login, refresh, logout and password reset; roles and RBAC; NGO registration, documents and admin review; campaigns with tiers, publishing, cover images, search and filters; matching React pages; 140 + 23 backend tests and 198 frontend tests.

## Phase 4: Donations, payments, receipts
| Doc | Purpose |
|---|---|
| [test-reports/phase-4.md](test-reports/phase-4.md) | Results, evidence per acceptance criterion (AC4.1 to AC4.11), bugs found, what is not verified |
| [design/architecture-decisions.md](design/architecture-decisions.md) | ADR-18 to ADR-24: verified-signature rule, idempotent webhooks, atomic raised amount, gateway interface, allocation maths, email outbox worker, monthly gifts |
| [api/openapi.yaml](api/openapi.yaml) | Donations, payments, webhook, monthly gifts, refund |

Code delivered in Phase 4: payment providers (mock and Razorpay test mode), donate, verify and webhook with one atomic success step, proportional allocation, PDF receipts with QR code, email outbox worker with retries over SMTP, monthly gifts with a recurring job, admin refund, matching React pages (donate box, payment window, My donations, pay-later page).

## Dashboards and UI polish
| Doc | Purpose |
|---|---|
| [design/ui-style-guide.md](design/ui-style-guide.md) | Section 9 (motion tokens, reduced motion, image rules) and section 10 (the donor, NGO and platform-admin dashboards) |
| [test-reports/dashboards-and-polish.md](test-reports/dashboards-and-polish.md) | Results and the visual review |
| [api/openapi.yaml](api/openapi.yaml) | `/me/dashboard`, `/me/ngo/dashboard`, `/admin/dashboard`, `/admin/donations`, `/admin/campaigns`, `/stats` |

Delivered: donor, NGO and platform-admin dashboards; admin pages for campaigns and donations (with refund); a redesigned home page (photo hero, live numbers, journey, category chips); page transitions, scroll reveals, counting numbers, growing progress bars, shimmer skeletons; 17 realistic demo campaigns with photographs and about 900 demo donations.

## Verification
Run `python scripts/verify_phase1.py` (Phase 1, regenerates the traceability matrix) and `powershell -File scripts/verify_all.ps1` (everything, all phases).
