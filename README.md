# Trust-NGO: Donation Transparency Tracker

Tracks the full journey of a donation: **Donation → Allocation → Milestone → Expense → Evidence → Verification → Audit trail**.

**Stack:** Go (Gin, GORM) · React 18 (Vite, Tailwind, TanStack Query) · PostgreSQL 15 · Docker

## Structure (MVC)
- `backend/` is the Go API: `models`, `repositories`, `services`, `controllers`, `views`, `routes`, `middleware`.
- `frontend/` is the React app: `models`, `services`, `controllers` (hooks), `views` (pages and components).
- `docs/` holds the SRS, UML, API spec, wireframes and the MVC guide. Start at [docs/README.md](docs/README.md).

## Run it

### Option A: Docker (everything in one command)
```bash
cp .env.example .env            # optional: change the database password
docker compose up --build
```
| Service | URL |
|---|---|
| Web app | http://localhost:5173 |
| API health | http://localhost:8080/healthz |
| Mail catcher (Mailpit) | http://localhost:8025 |

The API applies the database migrations automatically on start.

### Option B: without Docker
You need Go (version in `backend/go.mod`), Node 22 and PostgreSQL 15 or newer.
```bash
# 1. database
createdb trustngo

# 2. API
cd backend
cp .env.example .env            # then export its values, or set DATABASE_URL yourself
go run ./cmd/api                # http://localhost:8080

# 3. web app (new terminal)
cd frontend
npm install
npm run dev                     # http://localhost:5173 (proxies /api and /healthz to :8080)
```

## Test it
| What | Command |
|---|---|
| Backend unit tests | `cd backend && go vet ./... && go test ./...` |
| Backend integration tests (needs `DATABASE_URL`) | `cd backend && go test -tags integration ./tests/integration/...` |
| Frontend lint, tests, build | `cd frontend && npm run lint && npm test && npm run build` |
| Database migration + constraint tests (Windows, no Docker) | `powershell -File scripts/test_db.ps1` |
| Full stack end to end (Windows, no Docker) | `powershell -File scripts/test_e2e.ps1` |
| API spec and design-doc checks | `python scripts/verify_openapi.py` and `python scripts/verify_phase2.py` |
| Requirements checks (Phase 1) | `python scripts/verify_phase1.py` |

## Workflow
See [CONTRIBUTING.md](CONTRIBUTING.md): `main` ← `develop` ← `feature/*`, with Conventional Commits.
