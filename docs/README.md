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

## Verification
Run `python scripts/verify_phase1.py` to check the Phase 1 acceptance criteria and regenerate the traceability matrix.
