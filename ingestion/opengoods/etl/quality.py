"""Compute a 0..1 data-quality score for a transformed product record.

The score is a weighted blend of four signals (see ``docs/planning`` v2.0):

    completeness 0.4  — share of key fields that are populated
    authority    0.3  — trust weight of the contributing source(s)
    consistency  0.2  — agreement across multiple sources
    freshness    0.1  — recency of the data

Pure functions only (no DB, no network) so they are unit-testable. The result
is stored in ``product.quality_score`` by the loader.
"""

from __future__ import annotations

from typing import Any

W_COMPLETENESS = 0.4
W_AUTHORITY = 0.3
W_CONSISTENCY = 0.2
W_FRESHNESS = 0.1

# Single-source records cannot be cross-checked, so they get a neutral
# baseline rather than 0 (which would unfairly punish the OFF seed import).
SINGLE_SOURCE_CONSISTENCY = 0.6

# Key fields used for the completeness signal.
_KEY_FIELDS = (
    "name",
    "brand",
    "gtin",
    "category_path",
    "net_content_value",
)
_FOOD_FIELDS = (
    "nutriments",
    "ingredients_text",
)


def completeness(rec: dict[str, Any]) -> float:
    """Share of key product/food fields that are populated (0..1)."""
    checks: list[bool] = []
    for field in _KEY_FIELDS:
        checks.append(_present(rec.get(field)))
    food = rec.get("food") or {}
    for field in _FOOD_FIELDS:
        checks.append(_present(food.get(field)))
    checks.append(_present(rec.get("image_url")))
    if not checks:
        return 0.0
    return sum(1 for c in checks if c) / len(checks)


def freshness(age_days: float) -> float:
    """Linear recency decay over one year; clamps to [0, 1]."""
    if age_days <= 0:
        return 1.0
    return _clamp(1.0 - age_days / 365.0)


def score(
    rec: dict[str, Any],
    *,
    trust_weight: float = 0.0,
    consistency: float | None = None,
    age_days: float = 0.0,
) -> float:
    """Weighted quality score in [0, 1], rounded to 3 decimals.

    ``consistency`` is the cross-source agreement ratio; pass ``None`` for a
    single-source record to use the neutral baseline.
    """
    cons = SINGLE_SOURCE_CONSISTENCY if consistency is None else _clamp(consistency)
    raw = (
        W_COMPLETENESS * completeness(rec)
        + W_AUTHORITY * _clamp(trust_weight)
        + W_CONSISTENCY * cons
        + W_FRESHNESS * freshness(age_days)
    )
    return round(_clamp(raw), 3)


def _present(value: Any) -> bool:
    if value is None:
        return False
    if isinstance(value, (str, list, dict, tuple)):
        return len(value) > 0
    return True


def _clamp(v: float) -> float:
    return max(0.0, min(1.0, float(v)))
