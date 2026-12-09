"""Phase 1 acceptance-criteria verification for Trust-NGO.

Run from anywhere:  python scripts/verify_phase1.py
Exit code 0 = all automated checks pass. Also (re)generates:
  docs/srs/06-traceability.md   (FR -> user stories, story -> FRs)
  docs/srs/user-stories.csv     (importable backlog for GitHub Projects / Jira)
"""
import csv
import re
import sys
from collections import defaultdict
from decimal import Decimal
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SRS = ROOT / "docs" / "srs"
results = []


def check(ac, desc, ok, detail=""):
    results.append((ac, desc, ok, detail))


def read(p):
    return Path(p).read_text(encoding="utf-8")


# ---------- parse functional requirements ----------
func = read(SRS / "02-functional.md")
frs = {}  # id -> (module, priority)
module = None
for line in func.splitlines():
    m = re.match(r"^## (M\d): ", line)
    if m:
        module = m.group(1)
    r = re.match(r"^\| (FR-(\d+)\.(\d+)) \|.*\| ([MSC]) \|\s*$", line)
    if r:
        frs[r.group(1)] = (f"M{r.group(2)}", r.group(4))

# ---------- parse user stories ----------
stories_txt = read(SRS / "05-user-stories.md")
stories = []
for line in stories_txt.splitlines():
    if re.match(r"^\| US-\d+ \|", line):
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        stories.append(
            dict(id=cells[0], role=cells[1], story=cells[2],
                 frs=[x.strip() for x in cells[3].split(",")],
                 gwt=cells[4], pts=cells[5], phase=cells[6])
        )

# AC1.1 every module M1..M8 has >=1 FR
mods = defaultdict(int)
for _, (mod, _) in frs.items():
    mods[mod] += 1
missing = [f"M{i}" for i in range(1, 9) if mods[f"M{i}"] == 0]
check("AC1.1", "Every module M1-M8 has at least one numbered FR",
      not missing, f"FR per module: {dict(sorted(mods.items()))}" + (f"; missing {missing}" if missing else ""))

# FR summary table consistency (Must/Should/Could counts)
counts = defaultdict(lambda: defaultdict(int))
for fid, (mod, pri) in frs.items():
    counts[mod][pri] += 1
bad_rows = []
for line in func.splitlines():
    r = re.match(r"^\| M(\d) .*?\| (\d+) \| (\d+) \| (\d+) \| (\d+) \|$", line)
    if r:
        mod = f"M{r.group(1)}"
        exp = tuple(int(r.group(i)) for i in (2, 3, 4, 5))
        act = (counts[mod]["M"], counts[mod]["S"], counts[mod]["C"], sum(counts[mod].values()))
        if exp != act:
            bad_rows.append((mod, exp, act))
tot = re.search(r"\| \*\*Total\*\* \| \*\*(\d+)\*\* \| \*\*(\d+)\*\* \| \*\*(\d+)\*\* \| \*\*(\d+)\*\* \|", func)
tot_ok = bool(tot) and tuple(map(int, tot.groups())) == (
    sum(1 for v in frs.values() if v[1] == "M"), sum(1 for v in frs.values() if v[1] == "S"),
    sum(1 for v in frs.values() if v[1] == "C"), len(frs))
check("AC1.1b", "FR summary table matches the actual requirement rows",
      not bad_rows and tot_ok, f"mismatches: {bad_rows}; total row ok={tot_ok}; actual total={len(frs)}")

# AC1.2 unique IDs + every FR mapped to >=1 story
all_fr_rows = re.findall(r"^\| (FR-\d+\.\d+) \|", func, flags=re.M)
dups = {x for x in all_fr_rows if all_fr_rows.count(x) > 1}
fr_to_us = defaultdict(list)
unknown = []
for s in stories:
    for f in s["frs"]:
        if f not in frs:
            unknown.append((s["id"], f))
        fr_to_us[f].append(s["id"])
unmapped = [f for f in frs if f not in fr_to_us]
check("AC1.2", "FR IDs unique; every FR maps to >=1 user story; stories reference only real FRs",
      not dups and not unmapped and not unknown,
      f"dups={sorted(dups)} unmapped={unmapped} unknown_refs={unknown}")

# AC1.3 NFRs have a measurable target
nfr = read(SRS / "03-nfr.md")
nfr_rows = [l for l in nfr.splitlines() if re.match(r"^\| NFR-", l)]
unmeasurable = []
for l in nfr_rows:
    cells = [c.strip() for c in l.strip().strip("|").split("|")]
    target, how = cells[3], cells[4]
    if not (re.search(r"\d", target) and how):
        unmeasurable.append(cells[0])
check("AC1.3", "Every NFR has a numeric measurable target and a verification method",
      nfr_rows and not unmeasurable, f"{len(nfr_rows)} NFRs; without numeric target: {unmeasurable}")

# AC1.4 score spec formula, weights sum 100, no-data rule, fixtures reproduce
score = read(SRS / "04-score-spec.md")
w = [Decimal(x) for x in re.findall(r"^\| \d \| \*\*.*?\*\* \| (\d+)% \|", score, flags=re.M)]
has_rule = "renormalized" in score and "New NGO" in score
sys.path.insert(0, str(ROOT / "scripts"))
import score_reference as sr  # noqa: E402

exp = {"F1": 100, "F2": 77, "F3": 37, "F4": 100, "F5": 71, "F6": None}
fx_ok, fx_detail = True, []
for name, c, m in sr.FIXTURES:
    key = name.split()[0]
    got = sr.score(c, m)
    spec = re.search(rf"\| {key} .*?\| (\d+|none) \|", score)
    spec_v = None if (spec and spec.group(1) == "none") else (int(spec.group(1)) if spec else "missing")
    if not (got == exp[key] == spec_v):
        fx_ok = False
        fx_detail.append((key, got, exp[key], spec_v))
check("AC1.4", "Score spec: formula present, weights sum to 100, no-data rule, spec fixtures == reference code",
      len(w) == 5 and sum(w) == 100 and has_rule and fx_ok,
      f"weights={list(map(int, w))} sum={sum(w)} rule={has_rule} fixture_mismatch={fx_detail}")

# AC1.5 out-of-scope items
scope = read(SRS / "01-scope.md")
oos = scope.split("## 5. Out of Scope")[1].split("## 6.")[0].lower()
need = ["mobile app", "live payment settlement", "80g", "blockchain"]
check("AC1.5", "Out-of-scope list names mobile app, live payment settlement, 80G and blockchain",
      all(n in oos for n in need), f"missing: {[n for n in need if n not in oos]}")

# AC1.6 ~40 stories with G/W/T and estimates
pts_ok = all(s["pts"] in {"1", "2", "3", "5", "8", "13"} for s in stories)
gwt_ok = all(re.search(r"\bGiven\b", s["gwt"]) and re.search(r"\b(then|Then)\b", s["gwt"]) for s in stories)
ids_ok = [s["id"] for s in stories] == [f"US-{i:02d}" for i in range(1, len(stories) + 1)]
check("AC1.6", "About 40 user stories (38-50), each with G/W/T criteria and a Fibonacci estimate, IDs sequential",
      38 <= len(stories) <= 50 and pts_ok and gwt_ok and ids_ok,
      f"{len(stories)} stories; total points={sum(int(s['pts']) for s in stories)}; points_ok={pts_ok}; gwt_ok={gwt_ok}; ids_ok={ids_ok}")

# AC1.7 literature matrix
lit = read(ROOT / "docs" / "reports" / "literature-matrix.md")
sources = ["Milaap", "Ketto", "GiveIndia", "Charity Navigator",
           "Impact of Financial Transparency", "Blockchain Supported Charity",
           "Accountability Online", "What Impact"]
miss = [s for s in sources if s not in lit]
gap = "The gap is not the ability to donate" in lit
check("AC1.7", "Literature matrix covers all 8 sources and ends with the gap statement",
      not miss and gap, f"missing sources: {miss}; gap statement present={gap}")

# Other deliverables exist
deliv = [SRS / "01-scope.md", SRS / "02-functional.md", SRS / "03-nfr.md", SRS / "04-score-spec.md",
         SRS / "05-user-stories.md", ROOT / "docs/reports/literature-matrix.md",
         ROOT / "docs/uml/use-case.md", ROOT / "docs/design/ui-style-guide.md",
         ROOT / "CONTRIBUTING.md", ROOT / ".github/PULL_REQUEST_TEMPLATE.md",
         ROOT / ".github/ISSUE_TEMPLATE/task.md"]
check("DEL", "All Phase 1 deliverable files exist and are non-empty",
      all(p.exists() and p.stat().st_size > 0 for p in deliv),
      f"missing/empty: {[str(p.relative_to(ROOT)) for p in deliv if not (p.exists() and p.stat().st_size > 0)]}")

# Relative markdown links resolve
broken = []
for md in list((ROOT / "docs").rglob("*.md")) + [ROOT / "README.md"]:
    for _, target in re.findall(r"\[([^\]]+)\]\(([^)#\s]+)(?:#[^)]*)?\)", read(md)):
        if re.match(r"^(https?:|mailto:)", target):
            continue
        if not (md.parent / target).resolve().exists():
            broken.append((str(md.relative_to(ROOT)), target))
broken = [b for b in broken if "06-traceability" not in b[1]]  # generated below
check("LNK", "Relative markdown links resolve", not broken, f"broken: {broken}")

# ---------- generate traceability + CSV ----------
lines = ["# SRS 06: Traceability Matrix", "",
         "> Generated by `scripts/verify_phase1.py`. Do not edit by hand.", "",
         "## Requirement to user stories", "", "| FR | Module | Priority | User stories |", "|---|---|---|---|"]
for f in sorted(frs, key=lambda x: tuple(map(int, x[3:].split(".")))):
    lines.append(f"| {f} | {frs[f][0]} | {frs[f][1]} | {', '.join(fr_to_us[f])} |")
lines += ["", "## User story to requirements and phase", "", "| Story | Role | FRs | Pts | Phase |", "|---|---|---|---|---|"]
for s in stories:
    lines.append(f"| {s['id']} | {s['role']} | {', '.join(s['frs'])} | {s['pts']} | {s['phase']} |")
lines += ["", "## Story points per phase", "", "| Phase | Stories | Points |", "|---|---|---|"]
per = defaultdict(lambda: [0, 0])
for s in stories:
    per[s["phase"]][0] += 1
    per[s["phase"]][1] += int(s["pts"])
for ph in sorted(per):
    lines.append(f"| {ph} | {per[ph][0]} | {per[ph][1]} |")
(SRS / "06-traceability.md").write_text("\n".join(lines) + "\n", encoding="utf-8")

with open(SRS / "user-stories.csv", "w", newline="", encoding="utf-8") as fh:
    wr = csv.writer(fh)
    wr.writerow(["id", "title", "role", "requirements", "acceptance_criteria", "story_points", "phase", "labels"])
    for s in stories:
        wr.writerow([s["id"], s["story"], s["role"], ";".join(s["frs"]), s["gwt"], s["pts"], f"phase-{s['phase']}", f"phase-{s['phase']},story"])

# ---------- report ----------
print("PHASE 1 ACCEPTANCE CHECKS")
print("=" * 78)
fail = 0
for ac, desc, ok, detail in results:
    print(f"[{'PASS' if ok else 'FAIL'}] {ac}: {desc}")
    print(f"        {detail}")
    fail += (not ok)
print("=" * 78)
print("AC1.8 (guide sign-off) is a manual gate: PENDING")
print(f"Automated: {len(results) - fail}/{len(results)} passed")
sys.exit(1 if fail else 0)
