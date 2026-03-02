from forecasting.predictor import CostPredictor, BudgetAlertPredictor


def test_predictor_linear_growth():
    predictor = CostPredictor()
    costs = [10.0, 20.0, 30.0, 40.0, 50.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    predictor.fit(costs, timestamps)

    predictions = predictor.predict(3)
    assert len(predictions) == 3
    assert predictions[0] > 50.0
    assert predictions[1] > predictions[0]
    assert predictions[2] > predictions[1]


def test_predictor_stable_costs():
    predictor = CostPredictor()
    costs = [100.0, 100.0, 100.0, 100.0, 100.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    predictor.fit(costs, timestamps)

    predictions = predictor.predict(5)
    assert len(predictions) == 5
    for p in predictions:
        assert abs(p - 100.0) < 1.0


def test_predictor_unfitted_returns_zeros():
    predictor = CostPredictor()
    predictions = predictor.predict(3)
    assert predictions == [0.0, 0.0, 0.0]


def test_predictor_confidence_intervals():
    predictor = CostPredictor()
    costs = [10.0, 22.0, 28.0, 42.0, 48.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    predictor.fit(costs, timestamps)

    lower, upper = predictor.get_confidence_interval(3)
    predictions = predictor.predict(3)

    assert len(lower) == 3
    assert len(upper) == 3
    for i in range(3):
        assert lower[i] <= predictions[i]
        assert upper[i] >= predictions[i]


def test_confidence_intervals_unfitted():
    predictor = CostPredictor()
    lower, upper = predictor.get_confidence_interval(3)
    assert lower == [0.0, 0.0, 0.0]
    assert upper == [0.0, 0.0, 0.0]


def test_budget_alert_severity_critical():
    alert = BudgetAlertPredictor(budget_limit=100.0, current_spend=96.0)
    assert alert.severity() == "critical"


def test_budget_alert_severity_high():
    alert = BudgetAlertPredictor(budget_limit=100.0, current_spend=85.0)
    assert alert.severity() == "high"


def test_budget_alert_severity_medium():
    alert = BudgetAlertPredictor(budget_limit=100.0, current_spend=65.0)
    assert alert.severity() == "medium"


def test_budget_alert_severity_low():
    alert = BudgetAlertPredictor(budget_limit=100.0, current_spend=20.0)
    assert alert.severity() == "low"


def test_budget_alert_exhaustion_prediction():
    alert = BudgetAlertPredictor(budget_limit=1000.0, current_spend=500.0)
    costs = [50.0, 55.0, 60.0, 65.0, 70.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    alert.fit(costs, timestamps)

    step = alert.predict_exhaustion_step()
    assert step is not None
    assert step > 0


def test_budget_alert_no_exhaustion():
    alert = BudgetAlertPredictor(budget_limit=1000000.0, current_spend=0.0)
    costs = [1.0, 1.0, 1.0, 1.0, 1.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    alert.fit(costs, timestamps)

    step = alert.predict_exhaustion_step(max_horizon=10)
    assert step is None


def test_budget_alert_severity_with_fit():
    alert = BudgetAlertPredictor(budget_limit=100.0, current_spend=90.0)
    costs = [20.0, 25.0, 30.0, 35.0, 40.0]
    timestamps = [1.0, 2.0, 3.0, 4.0, 5.0]
    alert.fit(costs, timestamps)

    sev = alert.severity()
    assert sev in ("critical", "high")
