# Contributing

## Branching
- `main`: stable, demo-ready. Protected; merge by PR only.
- `develop`: integration branch. Feature PRs target this.
- `feature/<module>-<short-desc>`: e.g. `feature/auth-login`
- `fix/<short-desc>`, `docs/<short-desc>`, `chore/<short-desc>`

## Commits (Conventional Commits)
`feat(auth): add refresh token rotation`
Types: feat, fix, docs, style, refactor, test, chore, ci

## Pull requests
1. Branch from `develop`.
2. Keep PRs small (under about 400 lines).
3. Needs 1 approval and passing CI.
4. Squash-merge into `develop`; merge `develop` to `main` at the end of each phase.

## Releases
Tag at the end of each phase: `v0.1.0` (Phase 1) ... `v1.0.0` (final).
