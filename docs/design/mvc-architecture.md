# MVC Architecture: Trust-NGO

## Mapping

| MVC role | Backend (Go + Gin) | Frontend (React) |
|---|---|---|
| **Model** | `internal/models` (GORM entities), `internal/repositories` (DB access) | `src/models` (data shapes, constants), `src/services` (API calls) |
| **View** | `internal/views` (JSON presenters, response envelope, email HTML and PDF templates) | `src/views` (pages, components, layouts, charts) |
| **Controller** | `internal/controllers` (HTTP handlers) + `internal/routes` | `src/controllers` (hooks that coordinate services and views) |
| Business logic | `internal/services` (rules and transactions) | none (kept in the backend) |

The Go API uses MVC with an added service layer. Its "view" is the JSON representation and the generated emails and PDFs. The React SPA is the visual view.

## Request flow (backend)
```
HTTP request
  → routes → middleware (auth, rbac, rate limit, logger)
  → controller   (parse + validate via requests/, call service)
  → service      (business rules, DB transaction, audit log)
  → repository   (GORM queries on models)
  → views/presenters + responses (JSON envelope) → HTTP response
```

## Dependency rules
- `controllers` → `services`, `requests`, `views`. They never touch GORM.
- `services` → `repositories`, `providers`, `utils`. They never import Gin.
- `repositories` → `models`. They contain no business rules.
- `models` depend on nothing internal.
- `providers/*` (payment, storage, mailer) sit behind interfaces so mocks can replace them.

## Backend tree
```
backend/
├─ cmd/api/main.go                 entry point, wiring
├─ internal/
│  ├─ models/                      MODEL: entities (user, ngo, campaign, donation, milestone, ...)
│  ├─ repositories/                MODEL: data access, one per entity
│  ├─ services/                    business logic and transactions
│  ├─ controllers/                 CONTROLLER: Gin handlers
│  ├─ requests/                    input DTOs and validation
│  ├─ views/
│  │  ├─ responses/                JSON envelope, pagination, error format
│  │  ├─ presenters/               model → JSON view shape
│  │  ├─ emails/                   HTML email templates
│  │  └─ pdf/                      receipt and report builders
│  ├─ routes/                      route groups per module
│  ├─ middleware/                  auth, rbac, cors, rate_limit, logger, recover, request_id, security_headers
│  ├─ providers/                   payment (razorpay, mock), storage (local, cloudinary), mailer (smtp)
│  ├─ jobs/                        scheduler, email worker, recurring donations, score recalculation
│  ├─ config/  database/  utils/
├─ migrations/  docs/  uploads/  scripts/
└─ tests/{unit,integration,testdata}
```

## Frontend tree
```
frontend/src/
├─ models/        user, ngo, campaign, donation, milestone, expense, evidence, constants
├─ services/      apiClient + one service per API module
├─ controllers/   hooks: useAuth, useCampaigns, useDonation, useMilestones, ...
├─ views/
│  ├─ pages/{public,auth,donor,ngo,admin}
│  ├─ components/{common,layout,campaign,milestone,charts}
│  └─ layouts/    PublicLayout, DashboardLayout, AuthLayout
├─ routes/        AppRoutes, ProtectedRoute
├─ context/       AuthContext
├─ utils/  styles/  assets/
├─ App.jsx  main.jsx
```

## Example: "Donate" use case
| Layer | File |
|---|---|
| View | `views/components/campaign/DonateWidget.jsx` |
| Controller (FE) | `controllers/useDonation.js` |
| Service (FE) | `services/donationService.js`, `paymentService.js` |
| Route (BE) | `routes/donation_routes.go` |
| Controller (BE) | `controllers/donation_controller.go`, `payment_controller.go` |
| Request DTO | `requests/donation_request.go` |
| Service (BE) | `services/donation_service.go`, `payment_service.go`, `audit_service.go` |
| Repository | `repositories/donation_repository.go`, `allocation_repository.go`, `campaign_repository.go` |
| Model | `models/donation.go`, `allocation.go`, `campaign.go` |
| View (BE) | `views/presenters/donation_view.go`, `views/emails/templates/receipt.tmpl`, `views/pdf/receipt.go` |
