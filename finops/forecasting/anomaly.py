import numpy as np
from dataclasses import dataclass


@dataclass
class AnomalyResult:
    is_anomaly: bool
    score: float
    threshold: float
    message: str


def detect_spend_anomaly(
    cost_history: list[float],
    z_threshold: float = 3.0,
) -> AnomalyResult:
    if len(cost_history) < 10:
        return AnomalyResult(
            is_anomaly=False,
            score=0.0,
            threshold=z_threshold,
            message="insufficient data for anomaly detection",
        )

    costs = np.array(cost_history)
    latest = costs[-1]
    historical = costs[:-1]
    mean = float(np.mean(historical))
    std = float(np.std(historical))

    if std == 0:
        score = float('inf') if latest != mean else 0.0
    else:
        score = (latest - mean) / std

    is_anomaly = abs(score) > z_threshold

    message = "normal spending pattern"
    if is_anomaly:
        if score > 0:
            message = f"spending spike detected: {score:.2f} standard deviations above mean"
        else:
            message = f"spending drop detected: {abs(score):.2f} standard deviations below mean"

    return AnomalyResult(
        is_anomaly=is_anomaly,
        score=float(score),
        threshold=z_threshold,
        message=message,
    )
