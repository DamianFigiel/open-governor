from cost.pricing import calculate_cost, PRICING_TABLE, DEFAULT_PRICING


def test_calculate_cost_known_model():
    cost = calculate_cost("openai", "gpt-4o", 1000, 500)
    expected = 1000 * (2.50 / 1_000_000) + 500 * (10.00 / 1_000_000)
    assert abs(cost - expected) < 1e-10


def test_calculate_cost_unknown_model():
    cost = calculate_cost("unknown", "unknown-model", 1000, 500)
    expected = (
        1000 * DEFAULT_PRICING.input_cost_per_token
        + 500 * DEFAULT_PRICING.output_cost_per_token
    )
    assert abs(cost - expected) < 1e-10


def test_calculate_cost_zero_tokens():
    cost = calculate_cost("openai", "gpt-4o", 0, 0)
    assert cost == 0.0


def test_calculate_cost_anthropic():
    cost = calculate_cost("anthropic", "claude-3.5-sonnet", 1000, 1000)
    pricing = PRICING_TABLE["anthropic"]["claude-3.5-sonnet"]
    expected = (
        1000 * pricing.input_cost_per_token + 1000 * pricing.output_cost_per_token
    )
    assert abs(cost - expected) < 1e-10


def test_pricing_table_has_major_providers():
    assert "openai" in PRICING_TABLE
    assert "anthropic" in PRICING_TABLE
    assert "google" in PRICING_TABLE
