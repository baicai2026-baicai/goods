from opengoods.etl.quality import (
    SINGLE_SOURCE_CONSISTENCY,
    completeness,
    freshness,
    score,
)

FULL_REC = {
    "gtin": "3017624010701",
    "name": "Nutella",
    "brand": "Ferrero",
    "category_path": "food.snacks.chocolate",
    "net_content_value": 400,
    "image_url": "https://example.org/front.jpg",
    "food": {
        "nutriments": {"energy_kcal": 539},
        "ingredients_text": "sugar, palm oil, hazelnuts",
    },
}

EMPTY_REC: dict = {"food": {}}


def test_completeness_bounds():
    assert completeness(FULL_REC) == 1.0
    assert completeness(EMPTY_REC) == 0.0


def test_completeness_partial():
    rec = {"name": "X", "food": {}}
    # 1 of 8 key checks populated (5 product + 2 food + image).
    assert completeness(rec) == 1 / 8


def test_freshness_decay():
    assert freshness(0) == 1.0
    assert freshness(-5) == 1.0
    assert freshness(365) == 0.0
    assert 0.0 < freshness(182) < 1.0


def test_score_in_range_and_weights():
    s = score(FULL_REC, trust_weight=0.7)
    # full completeness(0.4) + authority(0.3*0.7) + baseline consistency(0.2*0.6)
    # + freshness(0.1*1) = 0.4 + 0.21 + 0.12 + 0.1 = 0.83
    assert s == 0.83
    assert 0.0 <= s <= 1.0


def test_score_clamps_inputs():
    assert score(FULL_REC, trust_weight=5.0, consistency=5.0) <= 1.0
    assert score(EMPTY_REC, trust_weight=-1.0, age_days=99999) >= 0.0


def test_consistency_default_baseline():
    with_default = score(FULL_REC, trust_weight=0.7)
    with_baseline = score(FULL_REC, trust_weight=0.7, consistency=SINGLE_SOURCE_CONSISTENCY)
    assert with_default == with_baseline
