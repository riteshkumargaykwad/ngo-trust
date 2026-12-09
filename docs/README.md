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
| [api/openapi.yaml](api/openapi.yaml) | OpenAPI 3 spec: 57 endpoints |
| [design/architecture-decisions.md](design/architecture-decisions.md) | Decision log (ADR) and API conventions |
| [design/wireframes.md](design/wireframes.md) | Wireframes of the 6 core screens at 3 breakpoints |
| [test-reports/phase-2.md](test-reports/phase-2.md) | Phase 2 results, evidence and open items |

Code delivered in Phase 2: SQL migration ackend/migrations/000001_init_schema.*, Go API core (config, database, middleware, response envelope, /healthz, GET /api/v1/categories), React shell with the design system page (/design), Docker Compose and CI.
## Verification
Run `python scripts/verify_phase1.py` (Phase 1, regenerates the traceability matrix) and `powershell -File scripts/verify_phase2_all.ps1` (everything in Phase 2).
