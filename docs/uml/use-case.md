# Use Case Diagram & Actors

## Actors
| Actor | Description |
|---|---|
| **Visitor** | Anonymous person; can browse public pages |
| **Donor** | Registered donor |
| **NGO Admin** | Representative of an NGO |
| **Platform Admin** | Operator who verifies NGOs and milestones |
| **Payment Gateway** | External test-mode gateway |
| **Email Service** | External SMTP service |

## Diagram
```mermaid
flowchart LR
  V([Visitor]):::actor
  D([Donor]):::actor
  N([NGO Admin]):::actor
  A([Platform Admin]):::actor
  PG([Payment Gateway]):::ext
  ES([Email Service]):::ext

  subgraph Trust-NGO
    UC1(Register / Login)
    UC2(Browse and search campaigns)
    UC3(View campaign and milestone timeline)
    UC4(Donate)
    UC5(Download receipt)
    UC6(Trace donation to evidence)
    UC7(View donor dashboard)
    UC8(View NGO transparency score)
    UC9(Register NGO and upload documents)
    UC10(Create and publish campaign)
    UC11(Define milestones)
    UC12(Add expenses and upload evidence)
    UC13(Submit milestone)
    UC14(View NGO dashboard)
    UC15(Review and approve or reject NGO)
    UC16(Verify or reject milestone)
    UC17(Verify audit chain and view audit log)
    UC18(Export reports)
    UC19(Send notifications)
  end

  V --- UC2
  V --- UC3
  V --- UC1
  D --- UC1
  D --- UC2
  D --- UC4
  D --- UC5
  D --- UC6
  D --- UC7
  D --- UC8
  D --- UC18
  N --- UC1
  N --- UC9
  N --- UC10
  N --- UC11
  N --- UC12
  N --- UC13
  N --- UC14
  A --- UC15
  A --- UC16
  A --- UC17
  A --- UC18
  UC4 --- PG
  UC19 --- ES

  classDef actor fill:#e0f2fe,stroke:#0369a1,color:#0c4a6e;
  classDef ext fill:#f1f5f9,stroke:#64748b,color:#334155;
```

## Key relationships
- `Donate` includes *Verify payment signature* and *Record donation and allocate funds* (one transaction).
- `Verify or reject milestone` extends to *Release funds* when approved.
- `Create and publish campaign` requires the NGO to be **verified**.
- Every use case that changes data includes *Write audit log*.
