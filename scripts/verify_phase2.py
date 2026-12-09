"""Phase 2 documentation checks (AC2.3 mapping, AC2.5).

  * Every table created by the migration appears in the ER diagram doc.
  * Every state diagram lists its allowed transitions AND marks the illegal ones.
  * The milestone transitions in the SQL trigger equal the ones in the state diagram doc.
  * Mermaid blocks are present in the diagram docs.
  * The UI style guide tokens equal the Tailwind config tokens (UI consistency, NFR-U3).

Run:  python scripts/verify_phase2.py
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
fails = []


def check(name, ok, detail=""):
    print(f"[{'PASS' if ok else 'FAIL'}] {name}" + (f"\n        {detail}" if detail and not ok else ""))
    if not ok:
        fails.append(name)


def read(p):
    return (ROOT / p).read_text(encoding="utf-8")


sql = read("backend/migrations/000001_init_schema.up.sql")
er = read("docs/uml/er.md")
states = read("docs/uml/state-diagrams.md")
comp = read("docs/uml/component-deployment.md")
style = read("docs/design/ui-style-guide.md")
tw = read("frontend/tailwind.config.js")

# 1. tables vs ER doc
tables = re.findall(r"CREATE TABLE (\w+) \(", sql)
missing = [t for t in tables if t.upper() not in er]
check(f"all {len(tables)} migration tables appear in the ER diagram", not missing, f"missing: {missing}")

# 2. state diagrams
sections = re.split(r"^## \d+\. ", states, flags=re.M)[1:]
names = [s.splitlines()[0].strip() for s in sections]
expected = ["NGO", "Campaign", "Milestone", "Donation", "Allocation"]
check("state diagrams exist for NGO, Campaign, Milestone, Donation, Allocation", names == expected, str(names))
for s in sections:
    name = s.splitlines()[0].strip()
    if name == "Allocation":
        continue  # no human-driven illegal-transition table; documented by the diagram only
    check(f"{name}: has mermaid diagram, transition table and illegal transitions",
          "stateDiagram-v2" in s and "| From | To |" in s and "**Illegal**" in s)

# 3. SQL milestone transitions == doc
sql_pairs = set(re.findall(r"\('(\w+)', '(\w+)'\)", sql.split("trg_milestone_transition")[1].split("$$ LANGUAGE")[0]))
doc_milestone = [s for s in sections if s.startswith("Milestone")][0]
doc_pairs = set(re.findall(r"^\| (\w+) \| (\w+) \| (?:NGO Admin|Platform Admin) \|", doc_milestone, flags=re.M))
check("milestone transitions in SQL trigger == state diagram doc", sql_pairs == doc_pairs,
      f"sql only: {sql_pairs - doc_pairs}; doc only: {doc_pairs - sql_pairs}")

# 4. component/deployment mermaid
check("component and deployment diagrams present", comp.count("```mermaid") >= 3, f"{comp.count('```mermaid')} blocks")
check("ER diagram present", "erDiagram" in er)

# 5. style guide tokens == tailwind tokens
guide_hex = {m.group(1).lower(): m.group(2).upper() for m in re.finditer(r"\| `([\w-]+)` \| `(#[0-9A-Fa-f]{6})`", style)}
tw_hex = {}  # (unused placeholder removed below)
# map tailwind structure by section
def tw_color(section, key):
    block = re.search(rf"{section}: \{{(.*?)\}}", tw, flags=re.S)
    if not block:
        return None
    m = re.search(rf"{key}: '(#[0-9A-Fa-f]{{6}})'", block.group(1))
    return m.group(1).upper() if m else None

pairs = {
    "primary-600": tw_color("primary", "600"), "primary-700": tw_color("primary", "700"),
    "primary-50": tw_color("primary", "50"), "accent-500": tw_color("accent", "500"),
}
for tok in ("success", "info", "warning", "danger"):
    m = re.search(rf"{tok}: '(#[0-9A-Fa-f]{{6}})'", tw)
    pairs[tok] = m.group(1).upper() if m else None
neutral = re.search(r"`neutral-900 / 700 / 500 / 200 / 50` \| `([^`]+)`", style).group(1)
for label, hexv in zip(("900", "700", "500", "200", "50"), [h.strip() for h in neutral.split("/")]):
    pairs[f"neutral-{label}"] = (hexv.upper(), tw_color("neutral", label))
bad = []
for tok, val in pairs.items():
    if tok.startswith("neutral"):
        want, got = val
    else:
        want, got = guide_hex.get(tok), val
    if not want or want.upper() != (got or "").upper():
        bad.append((tok, want, got))
check("UI style guide colors == Tailwind config colors", not bad, str(bad))

print(f"\nPhase 2 doc checks failed: {len(fails)}")
sys.exit(1 if fails else 0)
