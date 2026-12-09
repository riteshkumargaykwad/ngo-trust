# Wireframes: Core Screens

**Status:** text wireframes for the 6 screens in the review document. They follow [ui-style-guide.md](ui-style-guide.md) and are the reference for building the screens in Phases 3–6. A Figma file (hi-fi, with the same tokens) should be made by the team from this document. See *Open item* at the end.
**Breakpoints:** Mobile 360 px · Tablet 768 px · Desktop 1280 px. Layouts are described for all three.

Legend: `[ Button ]` · `( chip )` · `▓▓▓░░` progress · `▢` image · `≡` menu icon

---

## 1. Home page (`/`) · PublicLayout
**Built in Phase 2 (hero and status) and Phase 3 (campaign list).**

```
Desktop (1280)
┌────────────────────────────────────────────────────────────────────┐
│ ♥ Trust-NGO        Home  Campaigns  Design                [ Login ]│
├────────────────────────────────────────────────────────────────────┤
│ HERO (primary-50)                                                  │
│  Donate & Track                                                    │
│  See what happens after you donate.                                │
│  (Donation)→(Allocation)→(Milestone)→(Expense)→(Evidence)→(...)    │
│  [ Browse campaigns ]                                              │
├────────────────────────────────────────────────────────────────────┤
│ [ Search campaigns…            ] [Category ▾] [Sort ▾]             │
│ ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐        │
│ │ ▢ cover    │ │ ▢ cover    │ │ ▢ cover    │ │ ▢ cover    │        │
│ │ Title      │ │ Title      │ │ Title      │ │ Title      │        │
│ │ NGO ✓      │ │ NGO ✓      │ │ NGO ✓      │ │ NGO ✓      │        │
│ │ ▓▓▓▓░░ 62% │ │ ▓▓░░░░ 31% │ │ ▓▓▓▓▓░ 88% │ │ ▓░░░░░ 12% │        │
│ │ ₹1,24,000  │ │ …          │ │ …          │ │ …          │        │
│ │ 12 days    │ │            │ │            │ │            │        │
│ └────────────┘ └────────────┘ └────────────┘ └────────────┘        │
│                    « 1 2 3 »                                       │
├────────────────────────────────────────────────────────────────────┤
│ footer                                                             │
└────────────────────────────────────────────────────────────────────┘
```
| Breakpoint | Behaviour |
|---|---|
| 1280 | 4 cards per row, filters in one row |
| 768 | 2 cards per row, filters wrap to two rows |
| 360 | 1 card per row, nav collapses to `≡`, filters in a collapsible panel |

States: loading (skeleton cards) · empty (*No campaigns match your search*, with *Clear filters*) · error (message with *Try again*).

---

## 2. Login page (`/login`) · AuthLayout
**Phase 3.**
```
┌──────────────────────────────────────┐
│            ♥ Trust-NGO               │
│     ┌────────────────────────┐       │
│     │ Log in                 │       │
│     │ Email                  │       │
│     │ [____________________] │       │
│     │ Password               │       │
│     │ [____________________] │       │
│     │ Forgot password?       │       │
│     │ [      Log in        ] │       │
│     │ New here? Register     │       │
│     └────────────────────────┘       │
└──────────────────────────────────────┘
```
Centered card, max width 400 px at every breakpoint. Inline errors under each field; the generic login error reads *Email or password is incorrect.* and the locked account shows *Too many attempts. Try again in 15 minutes.*

---

## 3. Campaign creation (`/ngo/campaigns/new`) · DashboardLayout
**Phase 3 (wizard).**
```
Step indicator:  ① Basics ── ② Funding & tiers ── ③ Cover image ── ④ Review

Desktop: form on the left (2/3), live preview card on the right (1/3)
┌───────────────────────────────────┬──────────────────────┐
│ Title        [_______________]    │  PREVIEW             │
│ Category     [Eye-care      ▾]    │  ▢ cover             │
│ Story        [ text area     ]    │  Title               │
│ Target (₹)   [_______________]    │  ▓░░░░░ 0%           │
│ End date     [__ / __ / ____]     │  ₹0 of ₹1,00,000     │
│ Donation tiers                    │                      │
│  [₹500 ][Label ][Impact text ] ✕  │                      │
│  [ + Add tier ]                   │                      │
│ [ Back ]            [ Next ]      │                      │
└───────────────────────────────────┴──────────────────────┘
```
| Breakpoint | Behaviour |
|---|---|
| 1280 | Form plus preview side by side |
| 768 | Form full width; preview moves into step ④ |
| 360 | One field group per screen section; sticky *Next* button at the bottom |

Rules shown in the UI: only verified NGOs see this page (others see *Your NGO is pending verification*); the target cannot be lowered below the raised amount when editing.

---

## 4. NGO dashboard (`/ngo`) · DashboardLayout
**Phase 6.**
```
┌─────────┬──────────────────────────────────────────────────────┐
│ Sidebar │  Welcome, Helping Hands   (verified) (Score 82 Excellent)│
│ Overview│ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ │
│ Campaigns│ │Raised    │ │Spent     │ │Pending   │ │To fix    │ │
│ Milestones│ │₹4,20,000│ │₹2,10,000 │ │milestones│ │rejected  │ │
│ Reports │ │of ₹6,00,000│ │50%      │ │3         │ │1         │ │
│         │ └──────────┘ └──────────┘ └──────────┘ └──────────┘ │
│         │  Score breakdown (bars)      │ Needs your attention   │
│         │  Timeliness   ▓▓▓▓▓░ 80%     │ • Milestone 3 rejected │
│         │  Evidence     ▓▓▓▓▓▓ 95%     │   "Invoice unclear" →  │
│         │  Utilization  ▓▓▓▓░░ 70%     │ • Add receipts to 2    │
│         │  Verification ▓▓▓▓░░ 75%     │   expenses             │
│         │  Reporting    ▓▓▓░░░ 50%     │                        │
│         │  Campaigns table (status chips, progress, actions)    │
└─────────┴──────────────────────────────────────────────────────┘
```
| Breakpoint | Behaviour |
|---|---|
| 1280 | Sidebar fixed, 4 KPI cards in a row |
| 768 | Sidebar collapses to icons, 2 KPI cards per row |
| 360 | Sidebar becomes a top menu `≡`, KPIs stack, tables turn into cards |

---

## 5. Donor dashboard (`/me`) · DashboardLayout
**Phase 6.**
```
┌─────────┬──────────────────────────────────────────────────────┐
│ Sidebar │ Your giving                                          │
│ Overview│ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐      │
│ Donations│ │Donated  │ │Campaigns│ │Spent    │ │Utilised │      │
│ Receipts│ │₹25,000  │ │4        │ │₹15,000  │ │60%      │      │
│         │ └─────────┘ └─────────┘ └─────────┘ └─────────┘      │
│         │ ┌ Donut: allocated/spent/pending ┐ ┌ Line: over time ┐│
│         │ └─────────────────────────────────┘ └─────────────────┘│
│         │ ┌ Bar: utilisation per campaign ──────────────────────┐│
│         │ Impact: "Your gifts funded 38 eye screenings."         │
└─────────┴──────────────────────────────────────────────────────┘
```
Every chart has a legend, an empty state (*No donations yet*) and a text summary for screen readers. Money in `₹1,25,000.00` format.

---

## 6. Donation dashboard / trace (`/donations/:id`) · DashboardLayout
**Phase 5–6. The core "donate and track" screen.**
```
 Donation TN-2026-000123 · ₹5,000.00 · 05 Mar 2026 · ( success )   [ Receipt PDF ]

 ①Donated ── ②Allocated ── ③Milestone ── ④Spent ── ⑤Verified
   ✔           ✔             ✔             ✔          ✔
 ₹5,000      ₹5,000 to     "Screening    ₹4,200     (verified)
             Milestone 1   camp"         spent      12 Mar 2026

 Milestone 1 · Screening camp   ( verified ) ( released )
 ┌────────────────────────────────────────────────────────────┐
 │ Expense        Vendor     Amount      Evidence             │
 │ Medical kits   MedCo      ₹2,500.00   ▢ invoice.pdf  [View]│
 │ Venue          City Hall  ₹1,700.00   ▢ receipt.jpg  [View]│
 └────────────────────────────────────────────────────────────┘
 Verified by Platform Admin on 12 Mar 2026
 Audit trail (expand)   ▸ 5 events
```
| Breakpoint | Behaviour |
|---|---|
| 1280 | Five-step timeline horizontal |
| 768 | Timeline horizontal with shorter labels |
| 360 | Timeline vertical; tables become expense cards |

---

## Cross-screen rules
- Same Navbar, footer, spacing scale, card style and chip colors everywhere (style guide §1–§6).
- Each screen defines **loading**, **empty** and **error** states before it is built.
- All interactive elements are reachable by keyboard; images have alt text; status is always shown as text plus color.

## Open item
**AC2.6** asks for Figma frames at 3 breakpoints, approved by the guide. This document gives the structure and rules. The team still needs to draw the frames in Figma and get them approved. It is a manual task.
