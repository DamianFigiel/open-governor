import enum
from dataclasses import dataclass


class ActionType(str, enum.Enum):
    SUSPEND = "suspend"
    THROTTLE = "throttle"
    ALERT = "alert"


@dataclass
class KillSwitchAction:
    action_type: ActionType
    agent_id: str
    reason: str


async def execute_suspend(agent_id: str, reason: str):
    pass


async def execute_throttle(agent_id: str, reason: str, rate_limit: int = 10):
    pass


async def execute_alert(agent_id: str, reason: str, channels: list[str] | None = None):
    pass


async def execute_action(action: KillSwitchAction):
    handlers = {
        ActionType.SUSPEND: lambda: execute_suspend(action.agent_id, action.reason),
        ActionType.THROTTLE: lambda: execute_throttle(action.agent_id, action.reason),
        ActionType.ALERT: lambda: execute_alert(action.agent_id, action.reason),
    }
    handler = handlers.get(action.action_type)
    if handler:
        await handler()
