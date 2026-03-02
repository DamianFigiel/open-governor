import logging
from dataclasses import dataclass

from killswitch.actions import ActionType, KillSwitchAction, execute_action

logger = logging.getLogger(__name__)


@dataclass
class Rule:
    id: str
    scope: str
    scope_id: str
    threshold_amount: float
    threshold_window: str
    action: str
    enabled: bool


class KillSwitchEvaluator:
    def __init__(self):
        self.rules: list[Rule] = []

    def load_rules(self, rules: list[dict]):
        self.rules = [Rule(**r) for r in rules]

    def add_rule(self, rule: Rule):
        self.rules.append(rule)

    def remove_rule(self, rule_id: str):
        self.rules = [r for r in self.rules if r.id != rule_id]

    async def evaluate(
        self,
        agent_id: str,
        team_id: str,
        project_id: str,
        current_spend: float,
    ) -> list[KillSwitchAction]:
        triggered = []

        for rule in self.rules:
            if not rule.enabled:
                continue

            scope_match = False
            if rule.scope == "agent" and rule.scope_id == agent_id:
                scope_match = True
            elif rule.scope == "team" and rule.scope_id == team_id:
                scope_match = True
            elif rule.scope == "project" and rule.scope_id == project_id:
                scope_match = True

            if not scope_match:
                continue

            if current_spend >= rule.threshold_amount:
                action = KillSwitchAction(
                    action_type=ActionType(rule.action),
                    agent_id=agent_id,
                    reason=f"spend ${current_spend:.2f} exceeded threshold ${rule.threshold_amount:.2f} "
                    f"in window {rule.threshold_window}",
                )
                triggered.append(action)
                logger.warning(
                    f"kill switch triggered: {rule.action} for agent {agent_id} - {action.reason}"
                )
                await execute_action(action)

        return triggered
