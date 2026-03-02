from datetime import datetime, timedelta, timezone

from fastapi import APIRouter, Query

from cost.pricing import calculate_cost

router = APIRouter()


def _now_utc() -> datetime:
    return datetime.now(timezone.utc)


@router.get("/summary")
async def cost_summary(
    scope: str = Query("agent", description="agent, team, or project"),
    scope_id: str = Query(...),
    interval: str = Query("1h", description="1m, 5m, 1h, 1d"),
    hours: int = Query(24, description="Lookback window in hours"),
):
    return {
        "scope": scope,
        "scope_id": scope_id,
        "interval": interval,
        "from": (_now_utc() - timedelta(hours=hours)).isoformat(),
        "to": _now_utc().isoformat(),
        "total_cost": 0.0,
        "total_tokens": 0,
        "request_count": 0,
        "data_points": [],
    }


@router.get("/by-agent")
async def cost_by_agent(
    team_id: str = Query(None),
    project_id: str = Query(None),
    hours: int = Query(24),
):
    return {"agents": [], "total_cost": 0.0}


@router.post("/calculate")
async def calculate(
    provider: str = Query(...),
    model: str = Query(...),
    prompt_tokens: int = Query(...),
    completion_tokens: int = Query(...),
):
    cost = calculate_cost(provider, model, prompt_tokens, completion_tokens)
    return {
        "provider": provider,
        "model": model,
        "prompt_tokens": prompt_tokens,
        "completion_tokens": completion_tokens,
        "cost_usd": cost,
    }
