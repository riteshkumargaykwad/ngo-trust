# Phase 4 test report: Donations, payments, receipts

Date: 2026-12-10 · Branch: `feature/phase-4-donations` · Command: `powershell -File scripts/verify_all.ps1`

## Result

| Group | Result |
|---|---|
| Backend: 212 unit and database-backed service tests + 32 HTTP integration tests (244 top-level tests) | all pass |
| Service-layer statement coverage (gate 70%) | **85.9%** |
| Frontend: lint clean, **280 tests in 16 files** (Phase 3 had 198), production build | all pass |
| Database: 3 migrations up / down / up, **70 schema checks** | all pass |
| End to end (real API binary, real PostgreSQL, Vite proxy, real SMTP sink): **118 checks** | all pass |
| OpenAPI: valid, **66 / 66** endpoints documented | pass |
| Design-doc checks, Phase 1 checks | pass (Phase 1 link check needed this report to exist) |

Nothing was skipped. Database tests ran against a throwaway PostgreSQL started by `scripts/pg_temp.ps1`.

## Evidence per acceptance criterion

| AC | What was checked | Where |
|---|---|---|
| **AC4.1** success is one atomic step | Verified donation: status, receipt number `TN-YYYY-NNNNNN`, `paid_at`, raised amount, allocation(s), audit row (actor = donor) and receipt email row all present; raised = sum of successful donations = sum of allocations (also checked in SQL in the E2E run) | `TestVerify_SuccessUpdatesEverythingTogether`, `TestVerify_AllocatesAcrossMilestonesByBudget`, E2E "raised_amount = sum of donations = sum of allocations" |
| **AC4.2** bad signature changes nothing | Wrong signature, signature of another payment, other order id: 400; donation still `initiated`; no receipt, allocation, audit or email row; genuine signature still works afterwards | `TestVerify_InvalidSignatureChangesNothing`, `TestVerifyRejectsBadSignatureOverHTTP`, E2E forged-signature steps |
| **AC4.3** webhook idempotent | Same signed event delivered 4 times and 8 times concurrently: one success, one receipt email, one audit row, raised once; wrong or missing signature 400; changed body 400; unknown order, unused event: 200 and ignored | `TestWebhook_*`, `TestWebhookOverHTTPIsAuthenticatedAndIdempotent`, E2E (3 deliveries) |
| **AC4.5** rollback | Failure injected in the email outbox, the allocation insert and the audit insert: HTTP 500 and the donation is still `initiated` with no receipt number, no raised amount, no allocation, no audit and no email; the donor can then pay successfully with the healthy service | `TestComplete_RollsBackEverythingWhenAnyStepFails` (3 sub-tests) |
| **AC4.6** consistency under load | 50 donations with odd paise paid in parallel: `raised_amount` equals the exact sum, 50 distinct receipt numbers, allocations add up exactly | `TestParallelDonations_RaisedAmountEqualsSumExactly`; allocation maths also property-tested over 2000 random cases (`TestSplit_SumAlwaysExact_Randomised`) |
| **AC4.7** closed, draft, expired | Draft, closed, and ended campaigns refuse donations with 409 and create nothing; the end date itself is still accepted; amount below minimum, above 10,00,000, malformed, wrong tier: 422 on the right field | `TestDonate_*`, `TestCannotDonateToClosedCampaignOverHTTP`, E2E |
| **AC4.8** failed payment | `failed` donation: raised amount, allocations and emails untouched; reason stored; can be retried on the same order; a `failed` webhook after `success` is ignored | `TestFailedPayment_*`, `TestWebhook_FailedEventOnlyAffectsInitiatedDonations` |
| **AC4.9** receipt and refund | PDF starts with `%PDF`, contains receipt no., donor, NGO, campaign, `INR 1,25,000.50` style amount, payment id and an embedded QR image; refund: status, raised amount, allocations reversed, audit row with the reason, gateway failure changes nothing, second refund 409, released money cannot be refunded | `receipt_test.go`, `TestRefund_*`, `TestDonationHappyPathOverHTTP`, E2E |
| **AC4.10** email arrives | The real SMTP mailer delivered the receipt email and the NGO-approved email to an SMTP server (a small Python sink, `scripts/smtp_sink.py`) from the running API; retries with 1, 2, 4, 8 minute backoff, `failed` after 5 attempts, permanent errors fail at once, two workers never claim the same row | `smtp_test.go`, `email_service_test.go`, E2E |
| **AC4.11** progress updates | After verify the public campaign endpoint shows the new total on the next request; the frontend invalidates `campaign`, `campaigns` and `my-donations` after payment | HTTP test, E2E, `donate-widget.test.jsx` |

Also covered: RBAC matrix extended with 11 new routes (donor only, donor or admin, admin only, public webhook); mock checkout route is not registered with a real gateway; Razorpay client tested against a fake HTTP server (basic auth, paise amounts, refund, error text); webhook body limit (413); monthly gifts (create, list, cancel, due job once per cycle even with 4 concurrent runs, pause when the campaign closes); NGO edits never overwrite `raised_amount`.

## Bugs found by the tests and fixed

1. `CampaignRepository.Save` wrote every column, including `raised_amount`. An NGO editing a campaign while a donation arrived could have erased the donation from the total. `Save` now omits `raised_amount`; only the atomic `AddRaised` changes it (ADR-20, test `TestCampaignEditDoesNotOverwriteRaisedAmount`).
2. E2E: the SMTP sink did not start because the script path contains a space; arguments are now quoted. (This was a test-harness bug; the first run still showed the mail worker retrying with backoff as designed.)
3. Design docs said `failed → success` was illegal. With retry on the same order and late `captured` webhooks it is legal after signature verification, so the state diagram and ADR-19 were corrected.

## Not verified (please be aware)

* **No screenshots / no visual check.** No headless browser would start on this machine, so layout, spacing and the look of the donate box, payment window and My donations page were checked only through component tests, the style guide tokens and that the Vite dev server compiles every page. A person must open the app once and look.
* **Real Razorpay is untested.** The Razorpay client is tested against a fake server and against the documented signature rules, and the browser adapter against a fake `window.Razorpay`. It has not talked to Razorpay itself and has never opened the real checkout window.
* **Real mail providers and Mailpit** are untested; delivery was proven with a fake SMTP server (including AUTH and header-injection cases). STARTTLS against a real server is untested.
* **Docker Compose and GitHub Actions** were not run (Docker is not installed here); the compose file and CI were updated by reading, not executing.
* **PDF receipts use the standard Latin fonts.** Names in Devanagari or other scripts print as `?` in the PDF (the database and emails are fine). Embedding a Unicode font is a possible later improvement.
* Monthly gifts are semi-automated by design: the job creates an order and emails a payment link; saved-card auto-debit is out of scope.
* Sign-off items from earlier phases (AC1.8 guide approval, Figma AC2.6, first green GitHub CI run AC2.7) are still for the team.
