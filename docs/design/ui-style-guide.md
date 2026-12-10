# UI Style Guide (consistency rules for all phases)

Every screen built in Phases 2–7 must use these tokens and components. This guide is the reference for NFR-U3 and the Figma file. The tokens will be placed in `frontend/tailwind.config.js` and `frontend/src/styles/index.css` in Phase 2.

## 1. Color tokens
| Token | Hex | Use |
|---|---|---|
| `primary-600` | `#0F766E` | Primary buttons, links, active nav |
| `primary-700` | `#115E59` | Hover and pressed |
| `primary-50` | `#F0FDFA` | Light backgrounds, selected rows |
| `accent-500` | `#F59E0B` | Highlights, donation call to action |
| `success` | `#16A34A` | Verified, released, success |
| `info` | `#0284C7` | Submitted, informational |
| `warning` | `#D97706` | Pending, needs attention |
| `danger` | `#DC2626` | Rejected, failed, destructive |
| `neutral-900 / 700 / 500 / 200 / 50` | `#0F172A / #334155 / #64748B / #E2E8F0 / #F8FAFC` | Text, borders, page background |

All text on a background must reach a contrast ratio of at least 4.5:1.

## 2. Status chip colors (one source of truth)
| Entity | State | Chip color |
|---|---|---|
| NGO | pending / verified / rejected / suspended | warning / success / danger / neutral |
| Campaign | draft / active / completed / closed | neutral / info / success / neutral |
| Donation | initiated / success / failed / refunded | warning / success / danger / neutral |
| Milestone | planned / in_progress / submitted / verified / rejected | neutral / info / warning / success / danger |
| Allocation | reserved / released / reversed | warning / success / neutral |
| Monthly gift (subscription) | active / paused / cancelled | success / warning / neutral |
| Score band | Excellent / Good / Needs improvement / Poor / New NGO | success / info / warning / danger / neutral |

## 3. Typography
| Role | Font | Size / weight |
|---|---|---|
| Font family | Inter (fallback system-ui) | |
| H1 / H2 / H3 | | 30 / 24 / 20 px, semibold |
| Body | | 16 px, regular |
| Small and captions | | 14 / 12 px |
| Numbers (money, KPIs) | | tabular numerals, semibold |

## 4. Spacing, shape and elevation
- Spacing scale: 4, 8, 12, 16, 24, 32, 48 px (Tailwind `1, 2, 3, 4, 6, 8, 12`).
- Radius: 8 px for cards and inputs, 9999 px for chips and avatars.
- Shadow: a single `shadow-sm` for cards. A modal uses `shadow-lg`.
- Page container: max width 1200 px, 16 px side padding on mobile, 24 px on desktop.
- Breakpoints: 360 (mobile), 768 (tablet), 1280 (desktop).

## 5. Shared components (built once in `views/components/common`)
| Component | Rules |
|---|---|
| **Button** | Variants: primary, secondary, danger, ghost. Sizes: sm, md. Always shows a loading spinner and is disabled while loading. |
| **Input / Select / Textarea** | Label above field, helper text below, inline error text in `danger` with `aria-describedby`. |
| **Card** | White, radius 8, `shadow-sm`, 16 or 24 px padding. |
| **StatusChip** | Uses the table in section 2, and only that table. |
| **ProgressBar** | Primary color; shows the percent label; used for campaign and milestone progress. |
| **Modal** | Focus trapped, closes with Esc, a danger action needs a confirm step. |
| **Toast** | Top right; success (green), error (red); auto-dismiss in 5 s. |
| **Table** | Sticky header, zebra rows optional, empty state row with an icon and text. |
| **FileUpload** | Drag-and-drop plus button, shows file name, size, type and progress, and states the limits (PDF, JPG, PNG, 10 MB). |
| **EmptyState / Skeleton / Loader** | Every list and chart has all three states. |
| **TierCard** (campaign) | A radio card: label, amount (INR, Indian grouping), impact text. Selected = primary border and `primary-50` background. |
| **DonateWidget / CheckoutDialog** (donation) | Donate box: tiers, "Other amount", anonymous and monthly options, inline amount errors. Payment window is a Modal with four phases: ready, processing (not dismissible), success (receipt number and download), failed (reason and Try again). The test gateway panel is always labelled "Test payment: no real money is used". |

## 6. Layout patterns
| Layout | Used for |
|---|---|
| `PublicLayout` | Navbar (logo, Campaigns, Login or user menu), content, footer |
| `AuthLayout` | Centered card on a neutral background (login and register) |
| `DashboardLayout` | Left sidebar by role, top bar with notifications, content area |

## 7. Content and behavior rules
- **Money:** Indian format with the ₹ symbol, for example `₹1,25,000.00`. Dates are `DD MMM YYYY`.
- **Terms are fixed:** *Donation*, *Allocation*, *Milestone*, *Expense*, *Evidence*, *Verified*, *Released*, *Audit trail*. Use the same word everywhere.
- **Every async action** shows loading, then success or error. **Every list** has an empty state. **Every destructive action** asks for confirmation.
- **Errors** are plain-language and tell the user what to do. Never show raw server errors.
- **Accessibility:** visible focus ring, keyboard-reachable controls, `alt` text on images, form labels, and icons never carry meaning alone (add text).
- **Icons:** one set only (lucide-react).
- **Charts:** use Chart.js with the palette above; donut = allocated / spent / pending, line = donations over time, bar = per-campaign utilization. Always include a legend and an accessible text summary.

## 8. Screen inventory (from the review document)
Home · Login · Campaign creation · NGO dashboard · Donor dashboard · Donation dashboard. Further screens (register, campaign detail, milestone manager, admin review, audit log) follow the same patterns.
