CREATE DATABASE IF NOT EXISTS open_governor;

CREATE TABLE IF NOT EXISTS open_governor.agent_requests (
    timestamp DateTime64(3),
    request_id String,
    agent_id String,
    team_id String,
    project_id String,
    provider String,
    model String,
    prompt_tokens UInt32,
    completion_tokens UInt32,
    total_tokens UInt32,
    cost_usd Float64,
    latency_ms UInt64,
    status String,
    policy_decision String,
    prompt_text String DEFAULT '',
    response_text String DEFAULT ''
) ENGINE = MergeTree()
ORDER BY (timestamp, agent_id)
TTL toDateTime(timestamp) + INTERVAL 90 DAY;

CREATE TABLE IF NOT EXISTS open_governor.audit_events (
    timestamp DateTime64(3),
    event_id String,
    agent_id String,
    event_type String,
    action String,
    resource String,
    decision String,
    reasoning_chain String,
    prompt_hash String,
    response_hash String,
    correlation_id String,
    metadata_json String
) ENGINE = MergeTree()
ORDER BY (timestamp, agent_id, correlation_id)
TTL toDateTime(timestamp) + INTERVAL 365 DAY;

CREATE TABLE IF NOT EXISTS open_governor.cost_aggregates (
    timestamp DateTime64(3),
    agent_id String,
    team_id String,
    project_id String,
    interval String,
    total_cost Float64,
    total_tokens UInt64,
    request_count UInt64
) ENGINE = SummingMergeTree((total_cost, total_tokens, request_count))
ORDER BY (timestamp, agent_id, interval);

CREATE TABLE IF NOT EXISTS open_governor.compliance_flags (
    timestamp DateTime64(3),
    flag_id String,
    agent_id String,
    rule_id String,
    severity String,
    description String,
    resolved UInt8 DEFAULT 0
) ENGINE = MergeTree()
ORDER BY (timestamp, agent_id, severity);

CREATE MATERIALIZED VIEW IF NOT EXISTS open_governor.cost_by_agent_hourly
ENGINE = SummingMergeTree((total_cost, total_tokens, request_count))
ORDER BY (hour, agent_id)
AS SELECT
    toStartOfHour(timestamp) AS hour,
    agent_id,
    sum(cost_usd) AS total_cost,
    sum(total_tokens) AS total_tokens,
    count() AS request_count
FROM open_governor.agent_requests
GROUP BY hour, agent_id;
