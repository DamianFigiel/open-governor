from forecasting.burn_rate import calculate_burn_rate


def test_burn_rate_insufficient_data():
    result = calculate_burn_rate([], 3600, 1000.0)
    assert result.current_rate == 0.0
    assert result.severity == "low"


def test_burn_rate_single_point():
    result = calculate_burn_rate([10.0], 3600, 1000.0)
    assert result.current_rate == 0.0
    assert result.severity == "low"


def test_burn_rate_stable_cost():
    costs = [10.0, 10.0, 10.0, 10.0, 10.0]
    result = calculate_burn_rate(costs, 3600, 1000.0)
    assert result.current_rate > 0
    assert result.severity == "low"
    assert result.budget_remaining == 1000.0


def test_burn_rate_increasing_cost():
    costs = [1.0, 2.0, 4.0, 8.0, 16.0, 32.0, 64.0]
    result = calculate_burn_rate(costs, 3600, 100.0)
    assert result.predicted_rate > 0
    assert result.estimated_depletion_seconds > 0


def test_burn_rate_depletion_estimation():
    costs = [100.0, 100.0, 100.0, 100.0, 100.0]
    result = calculate_burn_rate(costs, 3600, 500.0)
    assert result.estimated_depletion_seconds > 0
    assert result.budget_remaining == 500.0
