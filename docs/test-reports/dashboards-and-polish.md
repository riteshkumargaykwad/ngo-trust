# Test report: dashboards, demo data and UI polish

Date: 2026-12-10 · Branch: `feature/dashboards-and-ui-polish` · Command: `powershell -File scripts/verify_all.ps1`

## What was added
* **Three dashboards**: donor (`/donor`), NGO (`/ngo`, fundraising insights for verified NGOs) and the previously missing **platform admin** (`/admin`), plus admin pages for campaigns (`/admin/campaigns`) and donations with refunds (`/admin/donations`).
* **API**: `GET /me/dashboard`, `/me/ngo/dashboard`, `/admin/dashboard`, `/admin/donations`, `/admin/campaigns`, and the public `GET /stats` (home page numbers). 70 endpoints documented.
* **Look and feel**: redesigned home page (photo hero, live numbers, journey, category chips, transparency and call-to-action sections), sticky blurred navbar, new footer, whole-card click targets, custom select, page transitions, scroll reveals, counting numbers, growing progress bars, shimmer skeletons, toast and modal motion. Everything respects `prefers-reduced-motion`.
* **Demo data** (`scripts/seed_demo.ps1`, `demo/demo-data.json`): 9 verified NGOs, 17 live campaigns across all 8 categories with 20 generated photographs, 3 NGOs waiting for review and 1 rejected, 12 donors and about 900 real donations made through the API, spread over 45 days, plus failed, unpaid, refunded and monthly ones.

## Automated results
All 11 groups of `verify_all.ps1` pass.

| Group | Result |
|---|---|
| Backend: 253 top-level Go tests (unit, database-backed service, HTTP integration); new: dashboards, admin lists, public stats, RBAC matrix entries for 6 new routes | all pass, service coverage **85.5%** |
| Frontend: lint clean, **333 tests** in 18 files (Phase 4 had 280), production build | all pass |
| Database: 3 migrations up/down/up, 70 schema checks | all pass |
| End to end (real API, PostgreSQL, SMTP sink, Vite): 17 new steps for dashboards, admin lists, public stats and page modules on top of the Phase 4 flow | all pass |
| OpenAPI valid, 70 / 70 endpoints documented; design-doc and Phase 1 checks | pass |

Bugs the new tests caught while writing them: daily and monthly chart points were bucketed in the database's local time zone instead of UTC, so every day showed 0 (fixed with an explicit UTC bucket); a test helper returned a mock from `beforeEach`, which Vitest treats as a cleanup function.

## Visual review (done in a real browser, by a separate reviewer)
The first pass found 11 problems; all were fixed and re-checked in the browser:

| Problem found | Fix | Re-checked |
|---|---|---|
| Hero and banner buttons were white text on a white background (two utility classes fighting) | New `light` and `glass` button variants (and a test that they set their own text color) | pass |
| "Raised so far" clipped in the stats strip | Compact format (`₹67.5 L`) | pass |
| Dropdown arrow drawn on a second line, selects 66 px tall (embedded browser) | One-line clipped select with its own chevron | pass |
| Sections invisible until well into the viewport | Reveal triggers as soon as the top edge enters the view | mostly pass |
| Modal backdrop covered only part of the page | Entrance animation no longer keeps a `transform` on page wrappers (it broke `position: fixed`) | pass |
| Navbar items wrapped onto two lines | No wrapping, no "Design system" link in the bar (now in the footer), name hidden on narrow widths | pass |
| Sidebar scrolled away | Sticky | pass |
| Admin tables wider than their card | Narrower columns | pass |
| Amount and badge wrapping in recent-donation and monthly-gift rows | Right column no longer wraps | pass |
| "Latest supporters" linked to the dashboard, not the campaign | API now sends `campaign_id` | pass |
| Card title click did not navigate when a click landed between the two lines of a wrapped title | The whole card is now one click target | see below |

Not a bug: the reviewer's clicks on the *centre of a two-line title's bounding box* hit the gap between the lines. Keyboard (Enter) and clicks on the photo worked. The whole card is now clickable anyway.

## Not verified
* The look on a real phone. The review used a desktop browser window (about 914 px wide, plus a 1280 px layout check) only.
* Animations were judged from short observations, not recordings.
* The photographs are AI-generated and the NGOs, people and registration numbers are fictional. They are for demonstration only and must not be shown as real organisations.
* Real Razorpay, Mailpit, Docker and GitHub Actions remain untested (as in the Phase 4 report).
