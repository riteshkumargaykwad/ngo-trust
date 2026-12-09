# SRS 02: Functional Requirements

**Priority (MoSCoW):** M = Must, S = Should, C = Could.
**Module names follow the review document (M1–M8).**
Each requirement has a unique ID and is mapped to user stories in [05-user-stories.md](05-user-stories.md); the generated mapping is in [06-traceability.md](06-traceability.md).

## M1: Auth & Roles
| ID | Requirement | Pri |
|---|---|---|
| FR-1.1 | A visitor can register as **Donor** or **NGO Admin** with name, email and password. Email must be unique. The password needs at least 8 characters, with 1 uppercase letter and 1 digit. | M |
| FR-1.2 | A registered user can log in with email and password and receives a short-lived JWT access token (15 minutes). A wrong email or password returns the same generic error. | M |
| FR-1.3 | A refresh token (7 days) is rotated on every use and stored only as a hash. Logout revokes it. Reuse of an old refresh token revokes the session. | M |
| FR-1.4 | Passwords are stored only as bcrypt hashes (cost 12). | M |
| FR-1.5 | Role-based access control with three roles (`donor`, `ngo_admin`, `platform_admin`). Every endpoint declares which roles may call it, and unauthenticated calls get 401 and unauthorized roles get 403. | M |
| FR-1.6 | After 5 failed logins within 15 minutes the account is temporarily locked (HTTP 429). | S |
| FR-1.7 | A user can view and update their own profile (name, phone). | S |
| FR-1.8 | A user can reset a forgotten password through an emailed one-time link that expires in 30 minutes. | S |

## M2: NGO Verification
| ID | Requirement | Pri |
|---|---|---|
| FR-2.1 | An NGO Admin can register an NGO with name, registration number (unique), address, city, state, website and description. A new NGO starts as `pending`. | M |
| FR-2.2 | The NGO can upload registration documents (PDF, JPG, PNG; up to 10 MB each). The file type is checked from the file content, not the extension, and a SHA-256 hash is stored. | M |
| FR-2.3 | A Platform Admin can see a queue of pending NGOs and open the uploaded documents. | M |
| FR-2.4 | A Platform Admin can approve an NGO. The NGO becomes `verified` and gets a verified badge. | M |
| FR-2.5 | A Platform Admin can reject an NGO. A written reason is mandatory. | M |
| FR-2.6 | An NGO Admin can see the current verification status and, if rejected, the reason. | M |
| FR-2.7 | A rejected NGO can correct details and re-upload documents to be reviewed again. | S |
| FR-2.8 | Every NGO approval and rejection is recorded in the audit log with the actor and reason. | M |

## M3: Campaign Management
| ID | Requirement | Pri |
|---|---|---|
| FR-3.1 | A **verified** NGO can create a campaign with title, description, category, target amount, deadline, cover image and donation tiers. | M |
| FR-3.2 | A campaign starts as `draft` and becomes visible to the public only after the NGO publishes it. | M |
| FR-3.3 | A campaign can be edited only in permitted states. The target cannot be lowered below the amount already raised. | M |
| FR-3.4 | Anyone can browse campaigns with search by text, filters (category, status, target range), sorting (newest, ending soon, most funded) and pagination. | M |
| FR-3.5 | Each campaign shows a live progress bar: raised ÷ target, and days left. | M |
| FR-3.6 | A campaign detail page shows story, tiers, NGO badge and score, milestones and updates. | M |
| FR-3.7 | The system provides categories (for example Healthcare, Education, Animal Welfare, Eye-care). Only the Platform Admin can add categories. | M |
| FR-3.8 | An NGO can close a campaign. The campaign is also marked `completed` once it reaches its goal and all milestones are verified. | S |
| FR-3.9 | An NGO can post text updates to a campaign. | S |

## M4: Donation & Allocation
| ID | Requirement | Pri |
|---|---|---|
| FR-4.1 | A donor can donate a fixed tier amount or a custom amount (above a minimum) to an active campaign. | M |
| FR-4.2 | Payment goes through a test-mode gateway. The payment signature is verified before the donation is marked successful. An invalid signature changes nothing. | M |
| FR-4.3 | On success, in **one database transaction**: the donation is marked successful, the campaign raised amount is increased, allocations are created, and an audit row and a receipt email are queued. If any step fails, all roll back. | M |
| FR-4.4 | Each donation is allocated to the campaign's milestone budgets. Allocated funds stay `reserved` until the milestone is verified. | M |
| FR-4.5 | The payment webhook is idempotent: the same payment id never creates two donations. | M |
| FR-4.6 | A donor can set up a monthly recurring donation. In test mode a scheduler creates the next order and emails a payment link. | S |
| FR-4.7 | A PDF receipt (receipt number `TN-YYYY-000123`, donor, NGO, campaign, amount, date and a QR code linking to the donation trace) can be downloaded. | M |
| FR-4.8 | A donor can choose to donate anonymously. The donor name is then hidden from public pages but kept in the audit trail. | S |
| FR-4.9 | A Platform Admin can mark a donation as refunded, which reverses the campaign total and the allocations. | S |
| FR-4.10 | Donations to a draft, closed or expired campaign are rejected. | M |
| FR-4.11 | A donor can see their donation history with status and receipt links. | M |

## M5: Milestone Tracking
| ID | Requirement | Pri |
|---|---|---|
| FR-5.1 | An NGO can define milestones for a campaign (title, description, budget, due date). The total of all milestone budgets cannot exceed the campaign target. | M |
| FR-5.2 | A milestone follows a fixed state machine: `planned → in_progress → submitted → verified` or `rejected → in_progress`. Any other transition is refused (HTTP 409). | M |
| FR-5.3 | An NGO can record expenses under a milestone (amount, vendor, date, category). The total expenses cannot exceed the milestone budget (enforced in the service and in the database). | M |
| FR-5.4 | An NGO can upload evidence for a milestone or expense (invoice, receipt, photo, report). The file type is checked from content, the size is capped at 10 MB, and a SHA-256 hash is stored. | M |
| FR-5.5 | A milestone can be submitted only with at least 1 expense and 1 evidence file. | M |
| FR-5.6 | A Platform Admin can approve or reject a submitted milestone. A rejection needs a reason, and the NGO is notified. | M |
| FR-5.7 | **Funds are released only on admin verification.** On approval the reserved allocations become `released` in a single transaction. | M |
| FR-5.8 | A donor can open a trace of their donation: donation → allocations → milestone → expenses → evidence → verification. | M |
| FR-5.9 | If the same file hash is reused for another expense, the system flags it to the admin. | S |
| FR-5.10 | The campaign page shows a public milestone timeline with status and evidence thumbnails. | M |

## M6: Donor Dashboard
| ID | Requirement | Pri |
|---|---|---|
| FR-6.1 | A donor dashboard shows total donated, campaigns supported, and funds allocated, spent and utilized %. | M |
| FR-6.2 | The dashboard has charts: utilization (donut), donations over time (line), and utilization per campaign (bar). | M |
| FR-6.3 | Each donation has a timeline: Donated → Allocated → Milestone → Spent → Verified. | M |
| FR-6.4 | An NGO dashboard shows raised vs target, pending milestones, rejected items to fix, and the transparency score with a breakdown. | M |
| FR-6.5 | A Platform Admin dashboard shows pending NGOs and milestones, platform totals and the audit chain status. | S |
| FR-6.6 | The donor dashboard shows an impact summary built from the donor's verified milestones. | S |

## M7: Audit & Reports
| ID | Requirement | Pri |
|---|---|---|
| FR-7.1 | Every state-changing action (for example donation, allocation, expense, milestone update, admin decision) writes an audit row with actor, role, action, entity, before and after values, IP and time. | M |
| FR-7.2 | Audit rows are immutable: the application cannot update or delete them (enforced by DB trigger and privileges). | M |
| FR-7.3 | Audit rows form a hash chain (`row_hash = SHA256(prev_hash + row content)`). An admin endpoint verifies the chain and reports the first broken row. | M |
| FR-7.4 | A Platform Admin can view and filter the audit log (actor, action, entity, date range) and export CSV. | M |
| FR-7.5 | Each NGO has a transparency score (0–100) computed by the formula in [04-score-spec.md](04-score-spec.md), with a stored breakdown. | M |
| FR-7.6 | A campaign expense report can be exported as PDF and CSV. | M |
| FR-7.7 | A completion report is generated when a campaign closes. | S |

## M8: Notifications
| ID | Requirement | Pri |
|---|---|---|
| FR-8.1 | A donor gets an email with the receipt after a successful donation. | M |
| FR-8.2 | An NGO Admin gets an email when the NGO is approved or rejected. | M |
| FR-8.3 | The NGO is emailed when a milestone is verified or rejected, and the donors of that campaign are emailed when a milestone is verified. | M |
| FR-8.4 | Donors of a campaign are emailed when the NGO posts a campaign update. | S |
| FR-8.5 | Emails are sent through an outbox with retries (max 5, exponential backoff). A permanent failure is recorded and not lost. | M |
| FR-8.6 | In-app notifications with an unread count. | S |
| FR-8.7 | A monthly donor impact digest email. | C |

## Summary
| Module | Must | Should | Could | Total |
|---|---|---|---|---|
| M1 Auth & Roles | 5 | 3 | 0 | 8 |
| M2 NGO Verification | 7 | 1 | 0 | 8 |
| M3 Campaign Mgmt | 7 | 2 | 0 | 9 |
| M4 Donation & Allocation | 8 | 3 | 0 | 11 |
| M5 Milestone Tracking | 9 | 1 | 0 | 10 |
| M6 Donor Dashboard | 4 | 2 | 0 | 6 |
| M7 Audit & Reports | 6 | 1 | 0 | 7 |
| M8 Notifications | 4 | 2 | 1 | 7 |
| **Total** | **50** | **15** | **1** | **66** |
