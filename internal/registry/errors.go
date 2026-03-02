package registry

import "errors"

var (
	ErrAgentNotFound    = errors.New("agent not found")
	ErrVersionNotFound  = errors.New("version not found")
	ErrApprovalNotFound = errors.New("approval not found")
)
