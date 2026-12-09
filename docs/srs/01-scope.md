# SRS 01: Scope, Objectives & Problem Statement

**Project:** Trust-NGO: Donation Transparency Tracker
**Institution:** PVG's College of Engineering & Technology & G. K. Pate (Wani) Institute of Management, Pune, Department of Computer Engineering
**Academic year:** 2026-27 · **Guide:** Prof. S. S. Kokil
**Team:** Nirbhay Pawar, Chaloba Dhadhwad, Kshitij Prabhudesai, Ritesh Gaykwad
**Source:** Project Review document (Stage Review 1)
**Version:** 1.0-draft (pending guide sign-off)

## 1. Problem Statement
Donors who contribute funds to NGOs may have limited verifiable visibility into how, when and where their contributions are used. NGOs lack a structured platform to demonstrate project-level accountability and to keep a clear trail connecting donations to allocation and expenditure.

### Gaps identified
1. No structured milestone-level tracking of funded projects.
2. Limited access to expenditure evidence (invoices, receipts, progress documents).
3. No integrated NGO verification workflow inside the donation platform.
4. Limited campaign-level visibility across causes (healthcare, animal welfare, education).
5. No unified audit trail connecting **donation → allocation → expense → evidence**.

## 2. Vision
Move from *"donate and forget"* to *"donate and track"*. Trust-NGO is **not** a replacement for existing fundraising platforms. It is a structured **transparency layer** for what happens after the donation.

**Unified donation journey:**
`Donation → Allocation → Milestone → Expense → Evidence → Verification → Audit trail`

## 3. Objectives
| ID | Objective |
|---|---|
| OBJ-1 | A role-based web platform connecting Donors, NGOs and Administrators with role-based access control |
| OBJ-2 | Milestone-based tracking: link each donation to its campaign allocation, expenditure and milestone |
| OBJ-3 | A structured audit trail of donations, allocations, expenses, milestone updates and administrative actions |
| OBJ-4 | NGO-hosted categorized campaigns (for example eye-care, animal vaccination, education) |
| OBJ-5 | Documented proof (invoices, receipts, photos, completion reports) uploaded per milestone |

## 4. In Scope
| Area | Included |
|---|---|
| **Platform** | Three roles (Donor, NGO Admin, Platform Admin); NGO registration and verification; campaigns with categories, targets and donation tiers |
| **Transparency** | Test-mode donation processing and fund allocation; milestone tracking; invoice, receipt, photo and PDF evidence uploads |
| **Accountability** | Donor dashboard with charts and timelines; email notifications; audit logging; PDF receipts and reports; transparency score |

## 5. Out of Scope (explicit)
| Item | Reason / when |
|---|---|
| **Mobile application** | Future scope; the web app will be responsive instead |
| **Live payment settlement** | Only test-mode gateway is used; no real money moves |
| **Government 80G integration** | Future scope; NGO 80G number is stored as plain data only |
| **Blockchain ledger** | Future scope; tamper-evidence is achieved with a database hash chain instead |

Also out of scope for this academic version: multi-currency, multi-language UI, KYC of donors, tax receipts for statutory filing, and a native payout/bank-transfer to NGOs.

## 6. Stakeholders & Users
| Role | Description | Primary goals |
|---|---|---|
| **Donor** | A registered individual who gives to campaigns | Find credible campaigns; see where money went; get receipts |
| **NGO Admin** | A representative of a registered NGO | Get verified; host campaigns; report milestones and expenses with proof |
| **Platform Admin** | Platform operator (team or institute) | Verify NGOs and milestones; monitor the audit trail |
| **Guide / Reviewer** | Academic evaluator | Assess completeness and quality |
| **Visitor (anonymous)** | Unregistered browser | Browse public campaigns and timelines |

## 7. Assumptions & Constraints
- A1: Payments run only in gateway **test mode** (Razorpay test keys, or a built-in Mock provider).
- A2: Evidence authenticity is established by **admin review plus file hashing**. There is no automated forgery detection.
- A3: The system is a **modular monolith**: Go (Gin, GORM) backend, React 18 frontend, PostgreSQL 15.
- A4: The project is delivered within about 16 weeks by a team of 4.
- C1: The technology stack is fixed by the review document: Go 1.22+, React 18, Tailwind, Chart.js, PostgreSQL 15+, JWT and bcrypt.
- C2: Free-tier hosting is assumed for deployment.

## 8. Success Measures
- A donor can follow any donation from payment to verified proof in the UI.
- Funds are marked *released* only after an admin verifies the related milestone.
- Any tampering with the audit log is detectable.
- All Acceptance Criteria in the phase plan are met and demonstrated to the guide.
