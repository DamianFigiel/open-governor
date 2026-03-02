package governor.rate_limit

default allow = true

deny[msg] {
    input.requests_in_window > input.max_requests_per_window
    msg := sprintf(
        "Rate limit exceeded for agent %s: %d requests (max %d)",
        [input.agent_id, input.requests_in_window, input.max_requests_per_window],
    )
}

allow = false {
    count(deny) > 0
}

violations := deny
