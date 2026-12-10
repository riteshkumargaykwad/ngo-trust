# State Diagrams

Each diagram lists the **allowed** transitions. Every transition not shown is **illegal** and the API answers HTTP 409. The same rules are enforced twice: in the service layer and (for milestones) in a database trigger.

## 1. NGO
```mermaid
stateDiagram-v2
  [*] --> pending: NGO registers
  pending --> verified: admin approves
  pending --> rejected: admin rejects (reason required)
  rejected --> pending: NGO resubmits
  verified --> suspended: admin suspends
  suspended --> verified: admin reinstates
```
| From | To | Who | Condition |
|---|---|---|---|
| (new) | pending | NGO Admin | registration complete |
| pending | verified | Platform Admin | documents reviewed |
| pending | rejected | Platform Admin | **reason mandatory** |
| rejected | pending | NGO Admin | details corrected, documents re-uploaded |
| verified | suspended | Platform Admin | reason recorded |
| suspended | verified | Platform Admin | |
| **Illegal** | pending→suspended · rejected→verified · verified→pending · suspended→rejected | | |

## 2. Campaign
```mermaid
stateDiagram-v2
  [*] --> draft: NGO creates (verified NGO only)
  draft --> active: publish
  active --> completed: goal reached and all milestones verified
  active --> closed: NGO closes
  draft --> closed: NGO discards
  completed --> [*]
  closed --> [*]
```
| From | To | Who | Condition |
|---|---|---|---|
| (new) | draft | NGO Admin | NGO status is `verified` |
| draft | active | NGO Admin | has at least 1 tier, valid dates |
| active | completed | System | `raised >= target` and every milestone `verified` |
| active | closed | NGO Admin | |
| draft | closed | NGO Admin | |
| **Illegal** | closed→active · completed→active · completed→closed · draft→completed | | donations are refused in any state except `active` |

## 3. Milestone
```mermaid
stateDiagram-v2
  [*] --> planned: NGO defines
  planned --> in_progress: NGO starts work
  in_progress --> submitted: has at least 1 expense and 1 evidence
  submitted --> verified: admin approves (funds released)
  submitted --> rejected: admin rejects (reason required)
  rejected --> in_progress: NGO fixes
  verified --> [*]
```
| From | To | Who | Condition |
|---|---|---|---|
| (new) | planned | NGO Admin | sum of budgets ≤ campaign target |
| planned | in_progress | NGO Admin | |
| in_progress | submitted | NGO Admin | ≥ 1 expense and ≥ 1 evidence file |
| submitted | verified | Platform Admin | allocations become `released` in the same transaction |
| submitted | rejected | Platform Admin | **reason mandatory**; `rejection_count` + 1 |
| rejected | in_progress | NGO Admin | |
| **Illegal** | planned→verified · planned→submitted · in_progress→verified · verified→anything · rejected→submitted | | funds never move on submit |

## 4. Donation
```mermaid
stateDiagram-v2
  [*] --> initiated: order created
  initiated --> success: signature verified
  initiated --> failed: payment failed
  failed --> success: same order paid again, signature verified
  success --> refunded: admin refunds
  refunded --> [*]
```
| From | To | Who | Condition |
|---|---|---|---|
| (new) | initiated | Donor | campaign is `active`, amount ≥ minimum |
| initiated | success | System | valid signature or webhook, idempotent |
| initiated | failed | System | gateway failure or declined test payment; totals untouched |
| failed | success | System | the donor retries the same order (or a late `captured` webhook arrives) and the signature is verified; same rules as initiated → success |
| success | refunded | Platform Admin | reverses `raised_amount` and allocations |
| **Illegal** | refunded→success · success→initiated · success→failed | | a repeated webhook for a finished payment does nothing; a `failed` event after `success` is ignored; a different payment id for a paid donation is 409 |

## 5. Allocation
```mermaid
stateDiagram-v2
  [*] --> reserved: donation succeeds
  reserved --> released: milestone verified
  reserved --> reversed: donation refunded
  released --> reversed: donation refunded
```
