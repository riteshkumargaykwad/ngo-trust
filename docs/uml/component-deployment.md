# Component & Deployment Diagrams

## Component diagram
```mermaid
flowchart TB
  subgraph Browser
    SPA["React SPA<br/>views / controllers (hooks) / services / models"]
  end

  subgraph API["Go API (Gin), modular monolith"]
    MW["middleware<br/>request id, logger, recover, CORS, security headers, auth, RBAC"]
    CTRL["controllers + routes"]
    REQ["requests (validation)"]
    SVC["services (rules and transactions)"]
    REPO["repositories (GORM)"]
    VIEW["views<br/>responses, presenters, emails, pdf"]
    JOBS["jobs<br/>email worker, scheduler, score recalculation"]
    PROV["providers (interfaces)<br/>payment, storage, mailer"]
  end

  DB[("PostgreSQL 15")]
  FS[("File storage<br/>local disk or Cloudinary")]
  PAY["Payment gateway<br/>Razorpay test or Mock"]
  SMTP["SMTP<br/>Mailpit in dev"]

  SPA -- "HTTPS JSON /api/v1" --> MW --> CTRL
  CTRL --> REQ
  CTRL --> SVC --> REPO --> DB
  CTRL --> VIEW
  SVC --> PROV
  JOBS --> SVC
  JOBS --> DB
  PROV --> FS
  PROV --> PAY
  PROV --> SMTP
```

**Dependency direction:** controllers → services → repositories → models. Controllers never import GORM, and services never import Gin (rules in [mvc-architecture.md](../design/mvc-architecture.md)).

## Deployment diagram (development)
```mermaid
flowchart LR
  Dev["Developer browser<br/>localhost:5173"] --> Web
  subgraph Compose["docker compose"]
    Web["web<br/>nginx + React build"]
    Api["api<br/>Go binary :8080"]
    Db[("db<br/>postgres:15")]
    Mail["mailpit<br/>SMTP :1025, UI :8025"]
  end
  Web -- "/api, /healthz" --> Api
  Api --> Db
  Api --> Mail
  Api --- Vol[("uploads volume")]
```

## Deployment diagram (production target, free tiers)
```mermaid
flowchart LR
  U["User browser"] --> CDN["Vercel / Netlify<br/>React static build"]
  U -- "HTTPS /api" --> API["Render / Railway / Fly.io<br/>Go container"]
  CDN -. "VITE_API_URL" .-> API
  API --> PG[("Neon / Supabase<br/>PostgreSQL")]
  API --> CL[("Cloudinary<br/>files")]
  API --> BR["Brevo / Mailtrap<br/>SMTP"]
  GH["GitHub Actions<br/>CI and CD"] --> CDN
  GH --> API
  UP["UptimeRobot"] -- "GET /healthz" --> API
```
