package governor.pii_detection

default allow = true

body := input.request.body

ssn_detected {
    regex.match(`\d{3}-\d{2}-\d{4}`, body)
}

credit_card_detected {
    regex.match(`\d{16}`, body)
}

email_detected {
    regex.match(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`, body)
}

detected_types[type] {
    ssn_detected
    type := "SSN"
}

detected_types[type] {
    credit_card_detected
    type := "credit_card"
}

detected_types[type] {
    email_detected
    type := "email"
}

deny[msg] {
    t := detected_types[_]
    msg := sprintf("PII detected: %s", [t])
}

allow = false {
    count(deny) > 0
}

violations := deny
pii_types := detected_types
