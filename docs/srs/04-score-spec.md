# SRS 04: Transparency Score Specification

The review document names a *transparency score* "based on accountability and documentation parameters" but does not define it. This document is the proposed definition. **Weights need guide approval.**

## 1. Definition
Each NGO has a score from **0 to 100**. A higher score means the NGO documents and verifies its spending more reliably. It is computed from five components, each between 0 and 1.

| # | Component | Weight | Formula |
|---|---|---|---|
| 1 | **Milestone timeliness** | 30% | `verified milestones on or before due date ÷ milestones that are due` |
| 2 | **Evidence coverage** | 25% | `expenses with at least 1 evidence file ÷ all expenses` |
| 3 | **Utilization** | 20% | `min(1, spent on verified milestones ÷ funds released)` |
| 4 | **Verification quality** | 15% | `milestones approved at first submission ÷ milestones decided` |
| 5 | **Reporting frequency** | 10% | `min(1, activity events in the last 30 days ÷ 4)`. An activity event is a milestone update, an expense added or a campaign update. |

**Weights sum to 100% (30 + 25 + 20 + 15 + 10 = 100).**

```
score = round( 100 × Σ (weight_i × component_i) / Σ weight_i  over components that have data )
```

## 2. Edge-case rules
| Case | Rule |
|---|---|
| **Component has no data** (its denominator is 0) | The component is left out, and the remaining weights are renormalized so they still sum to 100%. |
| **New NGO**: fewer than 2 milestones created in total | No numeric score is shown. The label is **"New NGO"**. The NGO is not ranked. |
| All components lack data | Treated as New NGO. |
| Utilization above 100% | Capped at 1. Expenses above the budget are not possible by rule FR-5.3. |
| Rejected milestone later approved | Counts as *not* approved at first submission. |
| Milestone with no due date | Excluded from timeliness. |
| Suspended NGO | The score is frozen and shown with a "Suspended" label. |

## 3. Recalculation
- **On events:** milestone verified or rejected, expense added, evidence added.
- **Nightly job:** recomputes all NGOs. This keeps the 30-day reporting window current.
- The stored result includes a `breakdown` JSON with every component value, weight and the inputs, so the UI can explain the number.

## 4. Display
| Score | Band | Label color (see UI style guide) |
|---|---|---|
| 80–100 | Excellent | success |
| 60–79 | Good | info |
| 40–59 | Needs improvement | warning |
| 0–39 | Poor | danger |
| none | New NGO | neutral |

The NGO dashboard shows a short tip for each weak component (for example *"Attach receipts to 3 expenses to raise Evidence coverage"*).

## 5. Reference fixtures (for Phase 6 unit tests)
These values are computed by [scripts/score_reference.py](../../scripts/score_reference.py), and the same cases must pass in the Go implementation.

| Fixture | Inputs (timeliness, evidence, utilization, verification, reporting) | Expected score | Band |
|---|---|---|---|
| F1 Perfect NGO | 1.0, 1.0, 1.0, 1.0, 1.0 | 100 | Excellent |
| F2 Mixed NGO | 0.8, 0.9, 0.7, 0.75, 0.5 | 77 | Good |
| F3 Weak NGO | 0.4, 0.5, 0.3, 0.25, 0.25 | 37 | Poor |
| F4 No reporting data | 1.0, 1.0, 1.0, 1.0, (none) | 100 | Excellent |
| F5 Divide-by-zero guard | (none), 0.8, (none), (none), 0.5 | 71 | Good |
| F6 New NGO (1 milestone) | any | none | New NGO |

## 6. Open points for the guide
1. Confirm or change the weights.
2. Confirm the target of 4 activity events per 30 days.
3. Confirm that a New NGO shows no number (as opposed to a provisional score).
