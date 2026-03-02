from cost.aggregator import CostAggregator


def test_aggregator_add_and_flush():
    agg = CostAggregator()
    agg.add("agent-1", "team-1", "proj-1", 10.0, 1000)
    agg.add("agent-1", "team-1", "proj-1", 5.0, 500)

    buckets = agg.flush()
    assert len(buckets) == 1
    assert buckets[0].total_cost == 15.0
    assert buckets[0].total_tokens == 1500
    assert buckets[0].request_count == 2


def test_aggregator_different_agents():
    agg = CostAggregator()
    agg.add("agent-1", "team-1", "proj-1", 10.0, 1000)
    agg.add("agent-2", "team-1", "proj-1", 20.0, 2000)

    buckets = agg.flush()
    assert len(buckets) == 2


def test_aggregator_flush_clears():
    agg = CostAggregator()
    agg.add("agent-1", "team-1", "proj-1", 10.0, 1000)
    agg.flush()

    buckets = agg.flush()
    assert len(buckets) == 0
