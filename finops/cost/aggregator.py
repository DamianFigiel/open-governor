from dataclasses import dataclass, field
from datetime import datetime, timezone


@dataclass
class CostBucket:
    timestamp: datetime
    agent_id: str
    team_id: str
    project_id: str
    total_cost: float = 0.0
    total_tokens: int = 0
    request_count: int = 0


class CostAggregator:
    def __init__(self):
        self._buckets: dict[str, CostBucket] = {}

    def _bucket_key(self, agent_id: str, interval: str, ts: datetime) -> str:
        if interval == "1m":
            truncated = ts.replace(second=0, microsecond=0)
        elif interval == "5m":
            truncated = ts.replace(minute=(ts.minute // 5) * 5, second=0, microsecond=0)
        elif interval == "1h":
            truncated = ts.replace(minute=0, second=0, microsecond=0)
        else:
            truncated = ts.replace(hour=0, minute=0, second=0, microsecond=0)
        return f"{agent_id}:{interval}:{truncated.isoformat()}"

    def add(
        self,
        agent_id: str,
        team_id: str,
        project_id: str,
        cost: float,
        tokens: int,
        interval: str = "1h",
    ):
        now = datetime.now(timezone.utc)
        key = self._bucket_key(agent_id, interval, now)
        if key not in self._buckets:
            self._buckets[key] = CostBucket(
                timestamp=now,
                agent_id=agent_id,
                team_id=team_id,
                project_id=project_id,
            )
        bucket = self._buckets[key]
        bucket.total_cost += cost
        bucket.total_tokens += tokens
        bucket.request_count += 1

    def flush(self) -> list[CostBucket]:
        buckets = list(self._buckets.values())
        self._buckets.clear()
        return buckets
