# Phase 2 Test Report: System Design

**Phase:** 2, System Design (see [phase-tasks-and-acceptance-criteria.md](../design/phase-tasks-and-acceptance-criteria.md))
**Environment:** Windows 11, Go 1.27 toolchain (module pinned to Go 1.25), Node 22, PostgreSQL 18 (local, throwaway cluster), Python 3.13. Docker is **not installed** on this machine.
**How to repeat:** `powershell -File scripts/verify_phase2_all.ps1` (or the individual scripts listed per row).

## Acceptance criteria

| AC | Criterion | Result | Evidence |
|---|---|---|---|
| AC2.1 | `docker compose up` starts db, api and web; `/healthz` returns 200 with DB `ok` | **Partly verified** | The same chain was run natively and passed: PostgreSQL, then the API binary (migrations applied on start), then the Vite web server. `/healthz` returned 200 with `database: ok`. See `scripts/test_e2e.ps1`. `docker-compose.yml` and both Dockerfiles are written, but **could not be built here (no Docker)**, so `docker compose up` itself still needs one run on a machine with Docker. |
| AC2.2 | Migration up, down, up on an empty database succeeds | **Pass** | `scripts/test_db.ps1`: UP (19 tables), DOWN (0 tables left), UP again, all without errors. |
| AC2.3 | Schema enforces amount > 0, unique email, foreign keys, and the audit trigger rejects UPDATE and DELETE | **Pass** | `backend/tests/sql/schema_test.sql`: 63 checks, run twice (fresh DB and after up-down-up). Covers positive amounts, case-insensitive unique email, FKs, unique payment id, 10 MB file cap, milestone budget vs target, expense vs budget, milestone transition rules, verified-NGO rule, and audit UPDATE, DELETE and TRUNCATE rejection. |
| AC2.4 | OpenAPI validates and covers 100% of the planned endpoints | **Pass** | `scripts/verify_openapi.py`: valid OpenAPI 3, 57 of 57 planned endpoints documented, auth rules and error and money schemas checked. |
| AC2.5 | Every state diagram lists allowed transitions and marks illegal ones | **Pass** | `scripts/verify_phase2.py`: NGO, Campaign, Milestone, Donation all have a diagram, a transition table and an *Illegal* row. The milestone transitions in the SQL trigger are identical to the diagram. |
| AC2.6 | Figma has the 6 screens at 3 breakpoints and the guide approves them | **Not done (manual)** | [wireframes.md](../design/wireframes.md) specifies all 6 screens at 360, 768 and 1280 px, with states. The team still has to draw the Figma frames and get the guide's approval. |
| AC2.7 | CI runs on every PR and blocks merge on lint or test failure | **Written, not yet proven** | `.github/workflows/ci.yml` has jobs for backend (architecture rules, vet, lint, unit and integration tests), migrations, frontend and docs. It only runs once the repo is pushed to GitHub, and the "block merge" part needs branch protection set on `main` and `develop`. |
| AC2.8 | Hello-world slice works from browser to database with no CORS errors | **Pass** | `scripts/test_e2e.ps1`: React dev server proxy, then API, then PostgreSQL returned the 8 seeded categories. Direct CORS checks: allowed origin gets 204 and allow-origin, unknown origin gets none, unknown preflight gets 403. |

## Test inventory

| Layer | Count | Command |
|---|---|---|
| SQL schema tests | 63 checks × 2 runs | `scripts/test_db.ps1` |
| Go unit tests (config, utils, responses, middleware, controllers, routes) | 47 tests in 6 packages, all passing | `cd backend && go test ./...` |
| Go integration (real DB, migrations run twice) | 2 tests | `go test -tags integration ./tests/integration/...` |
| Frontend (utils, API client, components, pages, routing, accessibility) | 35 tests | `cd frontend && npm test` |
| End-to-end harness | 35 checks | `scripts/test_e2e.ps1` |
| Spec and doc checks | OpenAPI (7), design docs (10) | `scripts/verify_openapi.py`, `scripts/verify_phase2.py` |

## Defects found and fixed during testing
| Found by | Defect | Fix |
|---|---|---|
| SQL tests | A test expected the duplicate-sequence rule but the budget rule fired first (test order) | Reordered the test |
| OpenAPI check | Two YAML descriptions contained commas inside flow mappings and silently produced invalid YAML | Quoted the strings |
| OpenAPI check | Five public read endpoints (updates, expenses, evidence, reports) were public in the spec but not in the checker's rule | Made it explicit that spending and proof are public reads |
| Frontend tests | Error-state test raced the second error message; retry policy lived in each hook | One retry policy in the app's query client; test waits for both messages |
| DB test harness | Server process kept the output pipe open and hung the script; psql notices were treated as errors | Start the server detached; check exit codes instead |
| gofmt | Placeholder files from Phase 1 had Windows line endings | Ran `gofmt -w` |

## What is **not** verified
1. **Real browser rendering.** Edge headless would not start on this machine (exit code 13), so there are no screenshots. Layout, colors and responsiveness are covered by DOM-level tests, a Vite and Tailwind build that compiles with the design tokens, and a check that the style guide colors equal the Tailwind config. Someone should open `http://localhost:5173` and `/design` once at 360, 768 and 1280 px.
2. **Docker images and `docker compose up`** (see AC2.1).
3. **GitHub Actions** (see AC2.7).
4. **Figma and guide approval** (see AC2.6).
5. `golangci-lint` is configured in CI but not installed locally. `go vet` and `gofmt` pass.

## Notes
- The Go module is pinned to Go 1.25 (what the latest dependency versions need), higher than the "Go 1.22+" in the review document. That still satisfies "1.22 or newer".
- The tests reach PostgreSQL over local TCP, which the sandbox of the assistant blocks, so the DB and end-to-end scripts were run outside it. On a normal machine they run as is.
