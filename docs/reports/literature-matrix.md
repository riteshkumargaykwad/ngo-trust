# Literature Matrix

**Source of findings:** Project Review document (Stage Review 1), slides 6–8 and references (slide 26).
**Verification status:** The findings below are taken from the review document. Before final submission, each platform entry should be re-checked against the live product, and each paper against its full text. Entries are marked ☐ (to verify) until that is done.

## A. Existing platforms

| # | Platform | Type | What it does well | Limitation relative to this project | Verified |
|---|---|---|---|---|---|
| 1 | **Milaap** (milaap.org) | Online fundraising | Campaign pages, donor contributions, strong fundraising and communication features | Surveyed functionality does not show a milestone-level donation → expense → evidence workflow | ☐ |
| 2 | **Ketto** (ketto.org) | Crowdfunding and campaigns | Medical and social campaigns | Centered on fundraising and campaign communication, not structured allocation → milestone → expenditure trails | ☐ |
| 3 | **GiveIndia** (giveindia.org) | Donation platform | Connects donors with causes and NGOs; good for discovery | Does not follow a deeper post-donation utilisation journey | ☐ |
| 4 | **Charity Navigator** (charitynavigator.org) | Charity evaluation | Evaluates charities on financial and accountability metrics | Focuses on assessment, not an end-to-end donation → milestone → evidence workflow | ☐ |
| 5 | **GiveTrack / BitGive** (bitgivefoundation.org) | Transparency-oriented giving (listed in References) | Listed as a reference for traceable giving | Not analysed in the review slides; to be studied | ☐ |

**Observation:** Existing systems address fundraising, charity discovery or charity evaluation. This project focuses on the journey of the donation after it is made.

## B. Research papers

| # | Paper (year) | What it contributes | Relevance / limitation for this project | Used in |
|---|---|---|---|---|
| 1 | *Impact of Financial Transparency on Donor Confidence: A Comparative Study on NGOs* (2025) | Examines the link between NGO financial transparency, accountability and donor confidence | Supports the motivation for showing financial information to donors; studies correlation, not an integrated tracking platform | Motivation; FR-6.x dashboards |
| 2 | *Blockchain Supported Charity System to Track the Utilization of Funds* (2023) | Shows traceability and tamper-evident records via blockchain and smart contracts | Shows the value of transaction-level traceability; blockchain is out of scope (future work). We use a DB hash chain | FR-7.2, FR-7.3 |
| 3 | Saxton & Guo, *Accountability Online: Understanding the Web-Based Accountability Practices of Nonprofit Organizations* (2011) | Analyses nonprofit web practices for accountability and reporting | Supports digital reporting norms that inform donor-facing interface and disclosure design | FR-5.10, FR-6.x |
| 4 | Ebrahim & Rangan, *What Impact? A Framework for Measuring the Scale and Scope of Social Performance* (2014) | A framework to measure the scale and scope of social performance | Gives a structure for linking progress and outcomes to accountability reporting; does not define an operational donation → evidence workflow | Milestones; FR-7.5 score |

**Research takeaway:** Transparency, accountability, traceability and impact measurement are established concepts. This project brings them together around a milestone-based donation workflow.

## C. Research gaps (from the surveyed systems)
| # | Gap | Addressed by |
|---|---|---|
| G1 | Limited milestone-level tracking | M5 (FR-5.1 to FR-5.10) |
| G2 | No donation-to-expense linkage | M4 allocations, FR-5.8 trace |
| G3 | Evidence and transactions are separate | FR-5.4, FR-5.8 |
| G4 | Verification and accountability not integrated into the donor-facing workflow | M2, FR-5.6, FR-5.7 |
| G5 | Fragmented transparency across fundraising, evaluation, traceability and impact | Unified journey, FR-7.5 score |

**Concluding gap statement:** The gap is not the ability to donate. It is the lack of a clear, structured journey showing what happens after the donation.

## D. Adopted / adapted / enhanced
| Capability | Basis | Approach |
|---|---|---|
| Online donations | Existing fundraising platforms | ADOPTED |
| Campaign management | Milaap, Ketto, GiveIndia | ADOPTED |
| NGO verification | Charity evaluation practices | ADAPTED |
| Milestone tracking | Accountability and project reporting | ENHANCED |
| Expense evidence | Financial transparency and reporting | ENHANCED |
| Audit trail | Accountability and transaction-record concepts | ENHANCED |
| Transparency score | Charity evaluation concepts | ADAPTED |
| Unified donation journey | Gap in surveyed systems | PROPOSED |
