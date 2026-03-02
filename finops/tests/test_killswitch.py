import pytest
from killswitch.evaluator import KillSwitchEvaluator, Rule


@pytest.mark.asyncio
async def test_evaluator_no_rules():
    evaluator = KillSwitchEvaluator()
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 100.0)
    assert len(actions) == 0


@pytest.mark.asyncio
async def test_evaluator_triggers_agent_rule():
    evaluator = KillSwitchEvaluator()
    evaluator.add_rule(Rule(
        id="rule-1",
        scope="agent",
        scope_id="agent-1",
        threshold_amount=50.0,
        threshold_window="1h",
        action="suspend",
        enabled=True,
    ))
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 75.0)
    assert len(actions) == 1
    assert actions[0].action_type.value == "suspend"


@pytest.mark.asyncio
async def test_evaluator_below_threshold():
    evaluator = KillSwitchEvaluator()
    evaluator.add_rule(Rule(
        id="rule-1",
        scope="agent",
        scope_id="agent-1",
        threshold_amount=100.0,
        threshold_window="1h",
        action="alert",
        enabled=True,
    ))
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 50.0)
    assert len(actions) == 0


@pytest.mark.asyncio
async def test_evaluator_disabled_rule():
    evaluator = KillSwitchEvaluator()
    evaluator.add_rule(Rule(
        id="rule-1",
        scope="agent",
        scope_id="agent-1",
        threshold_amount=10.0,
        threshold_window="1h",
        action="suspend",
        enabled=False,
    ))
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 100.0)
    assert len(actions) == 0


@pytest.mark.asyncio
async def test_evaluator_team_scope():
    evaluator = KillSwitchEvaluator()
    evaluator.add_rule(Rule(
        id="rule-1",
        scope="team",
        scope_id="team-1",
        threshold_amount=500.0,
        threshold_window="1h",
        action="throttle",
        enabled=True,
    ))
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 600.0)
    assert len(actions) == 1
    assert actions[0].action_type.value == "throttle"


@pytest.mark.asyncio
async def test_evaluator_remove_rule():
    evaluator = KillSwitchEvaluator()
    evaluator.add_rule(Rule(
        id="rule-1",
        scope="agent",
        scope_id="agent-1",
        threshold_amount=10.0,
        threshold_window="1h",
        action="suspend",
        enabled=True,
    ))
    evaluator.remove_rule("rule-1")
    actions = await evaluator.evaluate("agent-1", "team-1", "proj-1", 100.0)
    assert len(actions) == 0
