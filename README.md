# Trust-NGO: Donation Transparency Tracker

Tracks the full journey of a donation: **Donation → Allocation → Milestone → Expense → Evidence → Verification → Audit trail**.

**Stack:** Go (Gin, GORM) · React 18 (Vite, Tailwind, Chart.js) · PostgreSQL 15 · JWT · Docker

## Structure (MVC)
- `backend/` is the Go API: `models`, `repositories`, `services`, `controllers`, `views`, `routes`, `middleware`.
- `frontend/` is the React app: `models`, `services`, `controllers` (hooks), `views` (pages and components).
- `docs/` holds the SRS, UML, API docs, reports and the MVC guide: [docs/design/mvc-architecture.md](docs/design/mvc-architecture.md).

## Workflow
See [CONTRIBUTING.md](CONTRIBUTING.md): `main` ← `develop` ← `feature/*`, with Conventional Commits.

## Getting started
_To be filled in during Phase 2 (`docker compose up`)._
