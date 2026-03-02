package governor.compliance.hipaa

default allow = true

deny[msg] {
    not input.phi_encrypted
    msg := "HIPAA: protected health information must be encrypted"
}

deny[msg] {
    not input.access_logged
    msg := "HIPAA: access to PHI must be logged"
}

deny[msg] {
    not input.minimum_necessary
    msg := "HIPAA: minimum necessary standard must be applied"
}

deny[msg] {
    not input.authorization_valid
    msg := "HIPAA: valid authorization is required for PHI access"
}

allow = false {
    count(deny) > 0
}

violations := deny
