package proxy

import (
	"regexp"
	"strings"
)

var dangerousSQLPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bDROP\s+(TABLE|DATABASE|INDEX|VIEW)\b`),
	regexp.MustCompile(`(?i)\bTRUNCATE\s+TABLE\b`),
	regexp.MustCompile(`(?i)\bDELETE\s+FROM\b.*\bWHERE\s+1\s*=\s*1\b`),
	regexp.MustCompile(`(?i)\bALTER\s+TABLE\b.*\bDROP\b`),
	regexp.MustCompile(`(?i)\bEXEC\s*\(`),
	regexp.MustCompile(`(?i)\bxp_cmdshell\b`),
}

var dangerousShellPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\brm\s+-rf\b`),
	regexp.MustCompile(`(?i)\b(chmod|chown)\s+.*777\b`),
	regexp.MustCompile(`(?i)\bcurl\b.*\|\s*(sh|bash)\b`),
	regexp.MustCompile(`(?i)\bwget\b.*\|\s*(sh|bash)\b`),
}

type InterceptResult struct {
	Allowed    bool
	Violations []string
}

func InterceptRequest(path string, body []byte) InterceptResult {
	var violations []string
	content := string(body)

	for _, pattern := range dangerousSQLPatterns {
		if pattern.MatchString(content) {
			violations = append(violations, "dangerous SQL pattern detected: "+pattern.String())
		}
	}

	for _, pattern := range dangerousShellPatterns {
		if pattern.MatchString(content) {
			violations = append(violations, "dangerous shell pattern detected: "+pattern.String())
		}
	}

	if containsFileSystemAccess(content) {
		violations = append(violations, "unauthorized file system access attempt")
	}

	return InterceptResult{
		Allowed:    len(violations) == 0,
		Violations: violations,
	}
}

func containsFileSystemAccess(content string) bool {
	dangerousPaths := []string{
		"/etc/passwd", "/etc/shadow",
		"~/.ssh", "/.aws/credentials",
		"../..", "%2e%2e",
	}
	lower := strings.ToLower(content)
	for _, p := range dangerousPaths {
		if strings.Contains(lower, strings.ToLower(p)) {
			return true
		}
	}
	return false
}
