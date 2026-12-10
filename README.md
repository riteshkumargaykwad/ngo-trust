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
cp .env.example .env
# edit .env: set JWT_SECRET to 32+ random characters (openssl rand -base64 48)
#            optionally set SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD to create the first platform admin
docker compose up --build
```
| Service | URL |
|---|---|
| Web app | http://localhost:5173 |
| API health | http://localhost:8080/healthz |
| Mail catcher (Mailpit) | http://localhost:8025 |

The API applies the database migrations automatically on start. It refuses to start without `JWT_SECRET`. Docker Compose runs with the practice payment gateway and sends mail to Mailpit.

### Option B: without Docker
You need Go (version in `backend/go.mod`), Node 22 and PostgreSQL 15 or newer.
```bash
# 1. database
createdb trustngo

# 2. API
cd backend
cp .env.example .env     # set DATABASE_URL and JWT_SECRET (32+ chars); optionally SEED_ADMIN_*
# load the variables into your shell (the API reads real environment variables), then:
go run ./cmd/api         # http://localhost:8080

# 3. web app (new terminal)
cd frontend
npm install
npm run dev              # http://localhost:5173 (proxies /api and /healthz to :8080)
```

### Option C: Windows, no Docker (one command)
```powershell
powershell -File scripts/dev_start.ps1 -Seed    # starts PostgreSQL, API, mail catcher and web app, then fills it with demo data
powershell -File scripts/dev_stop.ps1            # stops everything (data is kept; add -Reset to wipe it)
```
Open http://localhost:5180. `-Seed` creates 9 verified NGOs with 17 live campaigns across all 8 categories (each with a photo), 3 NGOs waiting for review and 1 rejected, 12 donors and about 900 real donations (through the practice payment gateway) spread over the last 45 days, plus failed, unpaid and refunded ones. Receipt emails are written to `.dev/mail.txt`. Needs Go, Node 22, Python 3 and PostgreSQL 15+ (the script expects it in `C:\Program Files\PostgreSQL\18`).

| Role | Log in with | Lands on |
|---|---|---|
| Platform admin | `admin@demo.test` / `Admin-Demo-Passw0rd1` | Platform overview (`/admin`): NGO review, campaigns, donations and refunds |
| NGO admin | `ngo.aarogya@demo.test` (also `ngo@demo.test`, `ngo.vidyadeep@demo.test` ...) / `Demo-Passw0rd1` | NGO dashboard (`/ngo`) |
| Donor | `donor@demo.test` / `Demo-Passw0rd1` | Donor dashboard (`/donor`) |

The demo photos are in `demo/images` (generated, no people are real); `demo/demo-data.json` holds the NGOs, campaigns and donors, and `scripts/seed_demo.ps1` can be re-run safely against a running instance.

### Try the Phase 4 demo (donations)
1. Complete the Phase 3 demo below first, so a published campaign exists.
2. **Register** as a *Donor* (a separate account), open the campaign and choose a tier or type an amount. Tick *Give anonymously* or *Make this a monthly gift* if you like.
3. In the payment window, choose **Pay** (a clearly labelled *test payment*: no real money) or **Simulate a failed payment**.
4. After a successful payment the campaign's raised amount and progress bar update, the receipt appears under **My donations** (download as PDF), and the receipt email arrives in Mailpit (http://localhost:8025).
5. As the platform admin you can refund a donation with POST /api/v1/admin/donations/{id}/refund (see docs/api/openapi.yaml).

Payments use a built-in practice gateway by default (PAYMENT_PROVIDER=mock). To use Razorpay in test mode, set PAYMENT_PROVIDER=razorpay, the three RAZORPAY_* variables, and point a webhook for payment.captured and payment.failed at /api/v1/payments/webhook. Email needs SMTP_HOST (Mailpit is wired up in Docker Compose); without it emails stay queued and are not sent.

### Try the Phase 3 demo
1. **Register** as an *NGO admin* at `/register`, then open **Dashboard**, **Register your NGO** and upload a PDF.
2. Log in as the **platform admin** (the `SEED_ADMIN_*` account) and open **NGO review** to approve it.
3. Back as the NGO admin, **New campaign**: basics, funding and tiers, optional cover image, review, **Publish**.
4. Open the home page: the campaign is listed and can be searched, filtered, sorted and paged.

## Test it
One command runs every automated check (Windows, no Docker needed; it starts a throwaway PostgreSQL):
```powershell
powershell -File scripts/verify_all.ps1
```
| What | Command |
|---|---|
| Backend: unit, database-backed service tests, HTTP integration tests, coverage gate (service layer at least 70%) | `powershell -File scripts/test_backend.ps1` |
| Backend, quickly, without a database (database tests skip themselves) | `cd backend && go vet ./... && go test ./...` |
| Frontend lint, tests, build | `cd frontend && npm run lint && npm test && npm run build` |
| Database migrations up/down/up and schema rules | `powershell -File scripts/test_db.ps1` |
| Whole stack end to end (DB, API, web proxy, the demo flow above) | `powershell -File scripts/test_e2e.ps1` |
| API spec and design-doc checks | `python scripts/verify_openapi.py` and `python scripts/verify_phase2.py` |
| Requirements checks (Phase 1) | `python scripts/verify_phase1.py` |

An API collection for Postman or Insomnia can be imported from `docs/api/openapi.yaml`.
## Workflow
See [CONTRIBUTING.md](CONTRIBUTING.md): `main` ← `develop` ← `feature/*`, with Conventional Commits.
