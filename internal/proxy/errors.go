package proxy

import "errors"

var (
	ErrMissingPassport  = errors.New("missing passport or authorization header")
	ErrInvalidPassport  = errors.New("invalid passport format")
	ErrInvalidSignature = errors.New("invalid passport signature")
	ErrAgentSuspended   = errors.New("agent is suspended")
	ErrPolicyDenied     = errors.New("request denied by policy")
	ErrNoTarget         = errors.New("no target specified")
)
