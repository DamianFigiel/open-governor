import numpy as np
from dataclasses import dataclass


@dataclass
class BurnRateResult:
    current_rate: float
    predicted_rate: float
    budget_remaining: float
    estimated_depletion_seconds: int
    severity: str


def calculate_burn_rate(
    cost_history: list[float],
    time_intervals_seconds: int,
    budget_remaining: float,
) -> BurnRateResult:
    if not cost_history or len(cost_history) < 2:
        return BurnRateResult(
            current_rate=0.0,
            predicted_rate=0.0,
            budget_remaining=budget_remaining,
            estimated_depletion_seconds=0,
            severity="low",
        )

    costs = np.array(cost_history)
    current_rate = float(costs[-1] / time_intervals_seconds) if time_intervals_seconds > 0 else 0.0

    alpha = 0.3
    smoothed = [costs[0]]
    for c in costs[1:]:
        smoothed.append(alpha * c + (1 - alpha) * smoothed[-1])
    predicted_rate = float(smoothed[-1] / time_intervals_seconds) if time_intervals_seconds > 0 else 0.0

    if predicted_rate > 0:
        depletion = int(budget_remaining / predicted_rate)
    else:
        depletion = 0

    if predicted_rate > current_rate * 2:
        severity = "critical"
    elif predicted_rate > current_rate * 1.5:
        severity = "high"
    elif predicted_rate > current_rate * 1.1:
        severity = "medium"
    else:
        severity = "low"

    return BurnRateResult(
        current_rate=current_rate,
        predicted_rate=predicted_rate,
        budget_remaining=budget_remaining,
        estimated_depletion_seconds=depletion,
        severity=severity,
    )
