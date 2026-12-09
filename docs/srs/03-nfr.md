# SRS 03: Non-Functional Requirements

Every NFR has a **measurable target** and a **verification method**.

| ID | Category | Requirement | Measurable target | How verified |
|---|---|---|---|---|
| NFR-P1 | Performance | Read API latency | p95 < 800 ms at 100 concurrent users | k6 load test (Phase 7) |
| NFR-P2 | Performance | Donation API latency | p95 < 1500 ms excluding gateway time | k6 load test |
| NFR-P3 | Performance | Page load (home page) | Largest Contentful Paint < 3 s on a typical broadband connection | Lighthouse |
| NFR-P4 | Performance | List endpoints | Max page size 50, default 20 | Integration test |
| NFR-S1 | Security | Password policy | Minimum 8 characters, 1 uppercase, 1 digit; bcrypt cost 12 | Unit test |
| NFR-S2 | Security | Session lifetime | Access token 15 min; refresh token 7 days, rotated | Integration test |
| NFR-S3 | Security | Brute-force protection | Lock after 5 failed logins in 15 min; auth endpoints rate-limited to 10 requests/min per IP | Integration test |
| NFR-S4 | Security | Upload limit | 10 MB per file; only PDF, JPG, PNG; type checked from content | Upload tests |
| NFR-S5 | Security | Access control | 100% of endpoints covered by the RBAC matrix test | RBAC test |
| NFR-S6 | Security | Transport and headers | HTTPS in production; 100% of responses carry HSTS (max-age at least 31536000), CSP and X-Content-Type-Options | Header scan |
| NFR-S7 | Security | Secrets | 0 secrets in the repository or git history | gitleaks |
| NFR-S8 | Security | Known vulnerabilities | 0 critical or high findings open at release | govulncheck, npm audit |
| NFR-I1 | Integrity | Money handling | No floating point in money paths; `NUMERIC(14,2)` in DB | Code review and test |
| NFR-I2 | Integrity | Donation consistency | 50 parallel donations leave the campaign total equal to the exact sum | Concurrency test |
| NFR-I3 | Integrity | Audit immutability | 100% of UPDATE or DELETE attempts (0 successes) on the audit table are rejected for the app DB role | SQL test |
| NFR-A1 | Availability | Demo availability | 99% uptime during the evaluation window; `/healthz` responds in < 500 ms | Uptime monitor |
| NFR-A2 | Recoverability | Backups | 1 DB backup every 24 hours; at least 1 successful restore drill before release | Restore drill |
| NFR-U1 | Usability | Responsive design | Works at 360, 768 and 1280 px widths | Manual and Playwright |
| NFR-U2 | Usability | Accessibility | Keyboard-operable key flows; text contrast ratio at least 4.5:1; alt text on images | Lighthouse a11y score 90 or more |
| NFR-U3 | Usability | Consistency | 100% of screens use the shared tokens and components in the [UI style guide](../design/ui-style-guide.md); 0 hard-coded colors outside the token file | Design review and grep |
| NFR-U4 | Usability | Feedback | 100% of forms show inline validation; 100% of async actions show a loading state; 100% of failures show an error message | Manual test |
| NFR-C1 | Compatibility | Browsers | Latest 2 versions of Chrome, Firefox and Edge | Manual cross-browser pass |
| NFR-M1 | Maintainability | Test coverage | At least 70% coverage on the service layer | `go test -cover` |
| NFR-M2 | Maintainability | Architecture | 0 controller files import GORM and 0 service files import Gin (rules in [mvc-architecture.md](../design/mvc-architecture.md)) | Import check in CI |
| NFR-M3 | Maintainability | API documentation | 100% of endpoints documented in Swagger | Swagger check |
| NFR-D1 | Deployability | Setup effort | A new developer can run the project locally in 5 commands or fewer | README dry run |
| NFR-O1 | Observability | Logging | 100% of log lines carry a request id; 0 passwords, tokens or secrets in logs | Log review |
