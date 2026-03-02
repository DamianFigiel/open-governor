from fastapi import APIRouter, Query
from pydantic import BaseModel

router = APIRouter()


class KillSwitchRuleCreate(BaseModel):
    scope: str
    scope_id: str
    threshold_amount: float
    threshold_window: str
    action: str
    enabled: bool = True


class KillSwitchRuleResponse(BaseModel):
    id: str
    scope: str
    scope_id: str
    threshold_amount: float
    threshold_window: str
    action: str
    enabled: bool


@router.get("/rules")
async def list_rules(
    scope: str = Query(None),
    scope_id: str = Query(None),
):
    return {"rules": []}


@router.post("/rules")
async def create_rule(rule: KillSwitchRuleCreate):
    return {"id": "placeholder", **rule.model_dump()}


@router.delete("/rules/{rule_id}")
async def delete_rule(rule_id: str):
    return {"deleted": rule_id}


@router.post("/evaluate")
async def evaluate_rules(
    agent_id: str = Query(...),
):
    return {"agent_id": agent_id, "triggered": False, "actions": []}
