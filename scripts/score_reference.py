"""Reference implementation of the Trust-NGO transparency score (docs/srs/04-score-spec.md).

Run:  python scripts/score_reference.py
The Go implementation in Phase 6 must reproduce these fixtures.
"""
from decimal import Decimal, ROUND_HALF_UP

WEIGHTS = {
    "timeliness": Decimal("30"),
    "evidence": Decimal("25"),
    "utilization": Decimal("20"),
    "verification": Decimal("15"),
    "reporting": Decimal("10"),
}
ORDER = list(WEIGHTS)


def score(components, milestones_created=2):
    """components: dict name -> value in [0,1] or None (no data). Returns int or None (New NGO)."""
    if milestones_created < 2:
        return None
    present = {k: Decimal(str(v)) for k, v in components.items() if v is not None}
    if not present:
        return None
    total_w = sum(WEIGHTS[k] for k in present)
    weighted = sum(WEIGHTS[k] * v for k, v in present.items())
    return int((weighted / total_w * 100).quantize(Decimal("1"), rounding=ROUND_HALF_UP))


def band(s):
    if s is None:
        return "New NGO"
    if s >= 80:
        return "Excellent"
    if s >= 60:
        return "Good"
    if s >= 40:
        return "Needs improvement"
    return "Poor"


def comp(*vals):
    return dict(zip(ORDER, vals))


FIXTURES = [
    ("F1 Perfect NGO", comp(1.0, 1.0, 1.0, 1.0, 1.0), 2),
    ("F2 Mixed NGO", comp(0.8, 0.9, 0.7, 0.75, 0.5), 2),
    ("F3 Weak NGO", comp(0.4, 0.5, 0.3, 0.25, 0.25), 2),
    ("F4 No reporting data", comp(1.0, 1.0, 1.0, 1.0, None), 2),
    ("F5 Divide-by-zero guard", comp(None, 0.8, None, None, 0.5), 2),
    ("F6 New NGO (1 milestone)", comp(1.0, 1.0, 1.0, 1.0, 1.0), 1),
]

if __name__ == "__main__":
    assert sum(WEIGHTS.values()) == 100, "weights must sum to 100"
    for name, c, m in FIXTURES:
        s = score(c, m)
        print(f"{name:28s} score={s if s is not None else 'none':>4}  band={band(s)}")
