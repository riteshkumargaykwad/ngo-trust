# Phase 3 Test Report: Auth, NGO verification, Campaigns

**Phase:** 3 (see [phase-tasks-and-acceptance-criteria.md](../design/phase-tasks-and-acceptance-criteria.md))
**Environment:** Windows 11, Go 1.27 toolchain (module pinned to Go 1.25), Node 22, PostgreSQL 18 (throwaway local cluster), Python 3.13. No Docker.
**How to repeat everything:** `powershell -File scripts/verify_all.ps1` (11 groups, all passing at the time of writing).

## Result at a glance
| Group | Result | Detail |
|---|---|---|
| Phase 1 requirement checks | Pass | 10 of 10 |
| OpenAPI spec | Pass | valid; 62 of 62 endpoints documented (5 added in this phase) |
| Design documents | Pass | tables, state machines, style-guide colors equal the Tailwind config |
| Go format and vet | Pass | `gofmt` clean; `go vet -tags integration ./...` clean |
| Backend tests | Pass | 140 unit and database-backed service tests, 23 HTTP integration tests |
| Service-layer coverage | **86.0%** | gate is 70%; every package is above 74%, most above 85% |
| Frontend lint | Pass | no warnings or errors |
| Frontend tests | Pass | 198 tests in 13 files |
| Frontend production build | Pass | 368 KB JS (115 KB gzipped), 21 KB CSS |
| Database migrations | Pass | both migrations up, down, up; 65 schema checks, run twice |
| End to end | Pass | 69 checks: real API, real PostgreSQL, Vite proxy |

## Acceptance criteria
| AC | Criterion | Result | Evidence (test names) |
|---|---|---|---|
| AC3.1 | Register 201; duplicate email 409; weak password 422 with field errors | **Pass** | `TestAuthRegisterContract`, `TestAuthRegisterValidation`, `TestRegister_DuplicateEmailIs409CaseInsensitive`; E2E steps 1-4 |
| AC3.2 | Wrong password gives a generic 401; 5 failures in 15 min lock the account (429) | **Pass** | `TestAuthLoginIsGenericAndLocks`, `TestLogin_LocksAfterFiveFailures`, `TestLogin_FailuresOutsideTheWindowDoNotAccumulate`, `TestLogin_WrongPasswordAndUnknownEmailLookIdentical` |
| AC3.3 | Access token expires after 15 min; refresh rotates; reusing an old refresh token is refused and revokes the session | **Pass** | `TestJWT_ExpiresAfterFifteenMinutes`, `TestRefresh_ReusingAnOldTokenRevokesTheWholeSession`, `TestTokenLifecycle`; frontend `session.test.js` (single-flight refresh) |
| AC3.4 | Passwords only stored as bcrypt hashes | **Pass** | `TestRegister_CreatesUserWithBcryptHashOnly` reads the row and checks the bcrypt cost; E2E checks the hash prefix; refresh and reset tokens are stored only as SHA-256 |
| AC3.5 | RBAC matrix: every endpoint × role gives 200, 401 or 403 as defined | **Pass** | `TestRBACMatrix`: 28 routes × 4 identities, plus expired and garbage tokens on every protected route. It also fails if a route has no matrix entry |
| AC3.6 | NGO is created `pending`; only a platform admin can approve or reject | **Pass** | `TestNGO_CreateStartsPending`, `TestNGO_OnlyPlatformAdminsCanReview`, `TestNGOReviewOverHTTP` |
| AC3.7 | Rejection without a reason is 422; approve and reject write an audit row | **Pass** | `TestNGO_RejectNeedsAReason`, `TestNGO_ApproveVerifiesAndAudits`; E2E audit check |
| AC3.8 | Uploads reject wrong MIME even when renamed, and files over 10 MB; SHA-256 is stored | **Pass** | `TestUploadRejectsWrongTypeEvenWhenRenamed`, `TestUploadRejectsFilesOver10MB` (10 MB exactly passes, 10 MB + 1 byte fails with 413), `TestStoredSHA256MatchesTheFileOnDisk`; E2E |
| AC3.9 | Only a verified NGO can create a campaign (unverified: 403) | **Pass** | `TestCampaign_OnlyAVerifiedNGOCanCreate` (none, pending, rejected, donor, admin); the database trigger is a second guard |
| AC3.10 | List supports category, status, text filters; sort by newest, ending soon, most funded; pagination; correct progress percent and days left | **Pass** | `TestCampaign_ListSearchFilterSortPaginate`, `TestProgressPercent`, `TestDaysLeft`; frontend `home-detail.test.jsx` |
| AC3.11 | Target cannot be set below the amount raised | **Pass** | `TestCampaign_TargetCannotGoBelowWhatWasRaised`, `TestCampaignRulesOverHTTP` |
| AC3.12 | Protected pages redirect to login when signed out and show 403 for the wrong role | **Pass** | `routes.test.jsx` (5 routes signed out, 5 wrong-role cases, loading state, redirect back after login) |
| AC3.13 | All forms show inline validation errors and loading states | **Pass** | `auth-pages.test.jsx`, `ngo-pages.test.jsx`, `admin-pages.test.jsx`: every form is tested for inline errors, a disabled loading button, and server field errors |
| AC3.14 | Service-layer coverage at least 70%; CI green; API spec lists all Phase 3 endpoints | **Partly verified** | Coverage **86.0%** and the spec check pass locally. CI itself only runs once the repo is on GitHub (see below) |

## Bugs found by testing and fixed
| Found by | Defect | Fix |
|---|---|---|
| Frontend test | **`Modal` stole focus on every keystroke.** The setup effect re-ran on each parent render, so typing a rejection reason moved focus to the close button after one character | Effect now depends only on `open`; `onClose` is read through a ref |
| Service test | `expires_in` was 899 s instead of 900 because of a clock read between two calls | Reports the configured TTL |
| Service test | A test expected one audit row for a campaign that was edited twice | Test now states one row per successful edit |
| Integration test | The same test helper could not read array positions in JSON | Helper extended |
| Frontend test | Wizard let a campaign through with no tier (publishing then failed) | Step 2 now requires at least one complete tier; half-filled rows are reported field by field |
| Frontend test | TanStack Query passed an extra argument into `createNgo` | Wrapped so services receive only their payload |
| Manual review | Server messages like "choose a category" read badly when prefixed with the field name | Backend messages are now predicates ("is required", "does not exist"); frontend drops the `_id` suffix |
| Test harness | PowerShell split `-coverprofile=<path with a space>` into two arguments, so the integration package silently did not run and no coverage file was written | Flags are quoted |
| Test harness | Coverage was summed over duplicate blocks (one per test binary), reporting 15.9% | Blocks are merged: covered if any run executed them |
| Tooling | PowerShell `Set-Content -Encoding UTF8` added byte-order marks that `gofmt` rejected | BOMs stripped from 27 files |

## Security checks that are covered by tests
- Wrong email and wrong password return identical bodies and do equal bcrypt work (no account enumeration).
- Password reset answers the same for unknown emails; tokens are single use, expire after 30 minutes and end all sessions.
- JWT: expired, tampered, wrong-secret, `alg: none`, HS512, wrong issuer, unknown role and missing expiry are all rejected.
- Uploads: the type comes from the file's bytes; stored names are random; path traversal keys (`..`, absolute, backslash, NUL) cannot read anything; NGO documents are never served from the public `/files` route.
- Private documents download only for the owner and platform admins, with `nosniff` and `no-store`.
- Rate limit on `/auth/*` (429 with `Retry-After`).
- Logs never contain query strings, passwords or tokens (checked in the E2E run).
- Public NGO pages hide the registration number, review note and documents.

## What is not verified
1. **Real browser rendering.** Edge, Chrome and Firefox all refuse to start headless on this machine (exit code 13 or no output), so there are **no screenshots**. Layout, colors and the 360 / 768 / 1280 px behaviour are covered by DOM tests, the production build, and a check that the style-guide colors equal the Tailwind config, but nobody has looked at the pages in a browser yet. Please open `http://localhost:5173`, `/design`, `/login`, `/register`, a campaign page, `/ngo` and `/admin/ngos` at the three widths.
2. **Docker.** `docker compose up`, the Dockerfiles (non-root user, writable `/uploads` volume) and the `JWT_SECRET` requirement in `docker-compose.yml` have never been built.
3. **GitHub Actions.** The workflow was updated (coverage gate with a merged-block `awk` check) but only runs once the repo is pushed; branch protection must be switched on in GitHub.
4. **Cloudinary.** The provider is tested against a fake server (signature, multipart fields, errors) but not against the real service.
5. **Emails.** Password reset and NGO decisions are written to the `email_outbox` table. Nothing sends them until the worker in Phase 6.
6. **Two browser tabs refreshing at the same instant** can end the session (documented in ADR-13); a user would simply log in again.

## Notes
- The Phase 2 end-to-end script no longer runs the Go integration suite; `test_backend.ps1` owns that, and running both against one database polluted the category check.
- The API has no donor-facing pages yet (donating, dashboards and tracing arrive in Phases 4-6). The campaign page shows tiers and states that online donations open in the next release.