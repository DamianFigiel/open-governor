import numpy as np
from dataclasses import dataclass


@dataclass
class PredictionResult:
    predicted_values: list[float]
    lower_bound: list[float]
    upper_bound: list[float]


class CostPredictor:
    def __init__(self):
        self._slope: float = 0.0
        self._intercept: float = 0.0
        self._residual_std: float = 0.0
        self._fitted: bool = False
        self._last_timestamp: float = 0.0
        self._timestamp_step: float = 1.0

    def fit(self, cost_history: list[float], timestamps: list[float]) -> None:
        if len(cost_history) < 2 or len(timestamps) < 2:
            self._fitted = False
            return

        x = np.array(timestamps, dtype=np.float64)
        y = np.array(cost_history, dtype=np.float64)

        n = len(x)
        x_mean = np.mean(x)
        y_mean = np.mean(y)

        numerator = np.sum((x - x_mean) * (y - y_mean))
        denominator = np.sum((x - x_mean) ** 2)

        if denominator == 0:
            self._slope = 0.0
            self._intercept = float(y_mean)
        else:
            self._slope = float(numerator / denominator)
            self._intercept = float(y_mean - self._slope * x_mean)

        predictions = self._slope * x + self._intercept
        residuals = y - predictions
        self._residual_std = float(np.std(residuals))
        self._last_timestamp = float(x[-1])
        self._timestamp_step = float(np.mean(np.diff(x))) if n > 1 else 1.0
        self._fitted = True

    def predict(self, horizon_steps: int) -> list[float]:
        if not self._fitted:
            return [0.0] * horizon_steps

        future_timestamps = [
            self._last_timestamp + self._timestamp_step * (i + 1)
            for i in range(horizon_steps)
        ]
        return [
            max(0.0, self._slope * t + self._intercept)
            for t in future_timestamps
        ]

    def get_confidence_interval(
        self, horizon_steps: int
    ) -> tuple[list[float], list[float]]:
        if not self._fitted:
            return [0.0] * horizon_steps, [0.0] * horizon_steps

        predictions = self.predict(horizon_steps)
        z = 1.96

        lower = [max(0.0, p - z * self._residual_std) for p in predictions]
        upper = [p + z * self._residual_std for p in predictions]
        return lower, upper


class BudgetAlertPredictor:
    def __init__(self, budget_limit: float, current_spend: float):
        self._budget_limit = budget_limit
        self._current_spend = current_spend
        self._predictor = CostPredictor()

    def fit(self, cost_history: list[float], timestamps: list[float]) -> None:
        self._predictor.fit(cost_history, timestamps)

    def predict_exhaustion_step(self, max_horizon: int = 1000) -> int | None:
        if not self._predictor._fitted:
            return None

        cumulative = self._current_spend
        predictions = self._predictor.predict(max_horizon)

        for i, cost in enumerate(predictions):
            cumulative += cost
            if cumulative >= self._budget_limit:
                return i + 1
        return None

    def severity(self) -> str:
        ratio = self._current_spend / self._budget_limit if self._budget_limit > 0 else 0.0

        exhaustion = self.predict_exhaustion_step()

        if ratio >= 0.95 or (exhaustion is not None and exhaustion <= 2):
            return "critical"
        if ratio >= 0.80 or (exhaustion is not None and exhaustion <= 5):
            return "high"
        if ratio >= 0.60 or (exhaustion is not None and exhaustion <= 10):
            return "medium"
        return "low"
