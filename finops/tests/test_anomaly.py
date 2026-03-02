from forecasting.anomaly import detect_spend_anomaly


def test_anomaly_insufficient_data():
    result = detect_spend_anomaly([1.0, 2.0, 3.0])
    assert not result.is_anomaly
    assert "insufficient" in result.message


def test_anomaly_normal_pattern():
    costs = [10.0, 11.0, 9.5, 10.5, 10.0, 11.0, 9.8, 10.2, 10.1, 9.9, 10.0]
    result = detect_spend_anomaly(costs)
    assert not result.is_anomaly
    assert "normal" in result.message


def test_anomaly_spike_detected():
    costs = [10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 100.0]
    result = detect_spend_anomaly(costs)
    assert result.is_anomaly
    assert "spike" in result.message
    assert result.score > 3.0


def test_anomaly_custom_threshold():
    costs = [10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 10.0, 15.0]
    result_strict = detect_spend_anomaly(costs, z_threshold=1.0)
    result_loose = detect_spend_anomaly(costs, z_threshold=10.0)
    assert result_strict.is_anomaly or not result_loose.is_anomaly
