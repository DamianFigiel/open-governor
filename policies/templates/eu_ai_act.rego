package governor.compliance.eu_ai_act

default allow = true

deny[msg] {
    not input.risk_classification
    msg := "EU AI Act: risk classification must be provided"
}

deny[msg] {
    input.risk_classification == "high"
    not input.human_oversight
    msg := "EU AI Act: human oversight is required for high-risk AI systems"
}

deny[msg] {
    not input.transparency_disclosure
    msg := "EU AI Act: transparency disclosure is required"
}

deny[msg] {
    not input.data_governance
    msg := "EU AI Act: data governance documentation is required"
}

allow = false {
    count(deny) > 0
}

violations := deny
