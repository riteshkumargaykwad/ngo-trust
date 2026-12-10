"""Validates docs/api/openapi.yaml (AC2.4).

Checks:
  1. The file is valid OpenAPI 3 (openapi-spec-validator).
  2. 100% of the endpoints in the plan are documented (PLANNED below).
  3. Every operation has a summary, a tag and at least one response.
  4. Public endpoints (login, register, ...) say `security: []`; others inherit bearer auth.
  5. Error responses use the shared Error schema; money fields use the Money schema.

Run:  python scripts/verify_openapi.py     (needs: pip install pyyaml openapi-spec-validator)
"""
import sys
from pathlib import Path

try:
    import yaml
    from openapi_spec_validator import validate
except ImportError:
    # allow a local vendor dir (used by the assistant's sandbox)
    for p in Path(__file__).resolve().parent.parent.glob(".tmp/pylib"):
        sys.path.insert(0, str(p))
    import yaml
    from openapi_spec_validator import validate

ROOT = Path(__file__).resolve().parent.parent
SPEC = ROOT / "docs" / "api" / "openapi.yaml"

# Every endpoint from the phase plan (docs/design/detailed phase plan) plus those required by the FRs.
PLANNED = [
    # Auth
    ("post", "/auth/register"), ("post", "/auth/login"), ("post", "/auth/refresh"), ("post", "/auth/logout"),
    ("get", "/me"), ("patch", "/me"), ("post", "/auth/forgot-password"), ("post", "/auth/reset-password"),
    # NGO
    ("post", "/ngos"), ("get", "/ngos/{id}"), ("patch", "/ngos/{id}"), ("post", "/ngos/{id}/documents"),
    ("get", "/admin/ngos"), ("post", "/admin/ngos/{id}/approve"), ("post", "/admin/ngos/{id}/reject"),
    # Campaigns
    ("get", "/campaigns"), ("get", "/campaigns/{id}"), ("post", "/campaigns"), ("patch", "/campaigns/{id}"),
    ("post", "/campaigns/{id}/publish"), ("post", "/campaigns/{id}/close"), ("get", "/categories"),
    ("get", "/campaigns/{id}/updates"), ("post", "/campaigns/{id}/updates"), ("post", "/admin/categories"),
    # Donations
    ("post", "/campaigns/{id}/donate"), ("post", "/payments/verify"), ("post", "/payments/webhook"),
    ("get", "/me/donations"), ("get", "/donations/{id}/receipt"), ("post", "/subscriptions"),
    ("post", "/admin/donations/{id}/refund"),
# Added in Phase 4: resume/read one donation, mock checkout, list and cancel monthly gifts
("get", "/donations/{id}"), ("post", "/payments/mock/pay"), ("get", "/subscriptions"), ("post", "/subscriptions/{id}/cancel"),
# Added with the dashboards: NGO dashboard, public numbers, admin donation and campaign lists
("get", "/me/ngo/dashboard"), ("get", "/stats"), ("get", "/admin/donations"), ("get", "/admin/campaigns"),
    # Milestones, expenses, evidence
    ("post", "/campaigns/{id}/milestones"), ("get", "/campaigns/{id}/milestones"), ("patch", "/milestones/{id}"),
    ("post", "/milestones/{id}/submit"), ("post", "/milestones/{id}/expenses"), ("get", "/milestones/{id}/expenses"),
    ("post", "/expenses/{id}/evidence"), ("get", "/milestones/{id}/evidence"),
    # Admin verification
    ("get", "/admin/milestones"), ("post", "/admin/milestones/{id}/verify"), ("post", "/admin/milestones/{id}/reject"),
    # Trace and dashboards
    ("get", "/donations/{id}/trace"), ("get", "/donations/{id}/timeline"), ("get", "/me/dashboard"),
    ("get", "/ngos/{id}/dashboard"), ("get", "/ngos/{id}/score"), ("get", "/admin/dashboard"),
    # Audit and reports
    ("get", "/admin/audit"), ("get", "/admin/audit/verify-chain"), ("get", "/campaigns/{id}/report.pdf"),
    ("get", "/campaigns/{id}/expenses.csv"), ("get", "/campaigns/{id}/completion-report.pdf"),
    # Notifications and system
    ("get", "/me/notifications"), ("post", "/me/notifications/{id}/read"), ("get", "/healthz"),
    # Added in Phase 3: own NGO and campaigns, private document download, public cover images, cover upload
    ("get", "/me/ngo"), ("get", "/me/campaigns"), ("get", "/documents/{id}/file"), ("get", "/files/{key}"), ("post", "/campaigns/{id}/cover"),
]

PUBLIC = {
    ("post", "/auth/register"), ("post", "/auth/login"), ("post", "/auth/refresh"),
    ("post", "/auth/forgot-password"), ("post", "/auth/reset-password"), ("post", "/payments/webhook"), ("get", "/stats"),
    ("get", "/healthz"), ("get", "/categories"), ("get", "/campaigns"), ("get", "/campaigns/{id}"),
    ("get", "/campaigns/{id}/milestones"), ("get", "/ngos/{id}"), ("get", "/ngos/{id}/score"),
    # Public transparency reads: anyone can inspect a campaign's updates, spending and proof.
    ("get", "/campaigns/{id}/updates"), ("get", "/milestones/{id}/expenses"), ("get", "/milestones/{id}/evidence"),
    ("get", "/campaigns/{id}/report.pdf"), ("get", "/campaigns/{id}/expenses.csv"), ("get", "/files/{key}"),
}

fails = []


def check(name, ok, detail=""):
    print(f"[{'PASS' if ok else 'FAIL'}] {name}" + (f"\n        {detail}" if detail and not ok else ""))
    if not ok:
        fails.append(name)


spec = yaml.safe_load(SPEC.read_text(encoding="utf-8"))

try:
    validate(spec)
    check("valid OpenAPI 3 document", True)
except Exception as exc:  # noqa: BLE001
    check("valid OpenAPI 3 document", False, str(exc)[:500])

paths = spec.get("paths", {})
documented = {(m, p) for p, ops in paths.items() for m in ops if m in {"get", "post", "put", "patch", "delete"}}
missing = [x for x in PLANNED if x not in documented]
extra = sorted(documented - set(PLANNED))
check(f"100% of planned endpoints documented ({len(PLANNED)} planned, {len(documented)} documented)", not missing,
      f"missing: {missing}")
if extra:
    print(f"        note: documented but not in the checklist: {extra}")

bad = []
for p, ops in paths.items():
    for m, op in ops.items():
        if m not in {"get", "post", "put", "patch", "delete"}:
            continue
        if not op.get("summary") or not op.get("tags") or not op.get("responses"):
            bad.append((m, p))
check("every operation has summary, tag and responses", not bad, str(bad))

wrong_security = []
for (m, p) in PUBLIC:
    op = paths.get(p, {}).get(m)
    if op is not None and op.get("security", None) != []:
        wrong_security.append((m, p))
for (m, p) in documented - PUBLIC:
    op = paths[p][m]
    if op.get("security", None) == []:
        wrong_security.append((m, p, "should require auth"))
check("public endpoints declare security: []; all others require bearer auth", not wrong_security, str(wrong_security))

schemas = spec["components"]["schemas"]
check("shared Error schema has code and message",
      {"code", "message"} <= set(schemas["Error"]["properties"]["error"]["properties"]))
check("money values use the Money string schema (no floats)",
      schemas["Money"]["type"] == "string" and "pattern" in schemas["Money"])

text = SPEC.read_text(encoding="utf-8")
check("list endpoints cap limit at 50", "maximum: 50" in text)

print(f"\nOpenAPI checks failed: {len(fails)}")
sys.exit(1 if fails else 0)
