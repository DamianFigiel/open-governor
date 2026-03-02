package proxy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInterceptRequest_AllowsSafeSQL(t *testing.T) {
	result := InterceptRequest("/api/query", []byte("SELECT * FROM users WHERE id = 1"))
	assert.True(t, result.Allowed)
	assert.Empty(t, result.Violations)
}

func TestInterceptRequest_BlocksDropTable(t *testing.T) {
	result := InterceptRequest("/api/query", []byte("DROP TABLE users"))
	assert.False(t, result.Allowed)
	assert.NotEmpty(t, result.Violations)
}

func TestInterceptRequest_BlocksTruncateTable(t *testing.T) {
	result := InterceptRequest("/api/query", []byte("TRUNCATE TABLE users"))
	assert.False(t, result.Allowed)
	assert.NotEmpty(t, result.Violations)
}

func TestInterceptRequest_BlocksXpCmdshell(t *testing.T) {
	result := InterceptRequest("/api/query", []byte("EXEC xp_cmdshell 'dir'"))
	assert.False(t, result.Allowed)
	assert.NotEmpty(t, result.Violations)
}

func TestInterceptRequest_BlocksDangerousShell(t *testing.T) {
	result := InterceptRequest("/api/exec", []byte("rm -rf /"))
	assert.False(t, result.Allowed)
	assert.NotEmpty(t, result.Violations)
}

func TestInterceptRequest_BlocksFileSystemAccess(t *testing.T) {
	result := InterceptRequest("/api/read", []byte("reading /etc/passwd"))
	assert.False(t, result.Allowed)
	assert.Contains(t, result.Violations[0], "file system")
}

func TestInterceptRequest_BlocksPathTraversal(t *testing.T) {
	result := InterceptRequest("/api/file", []byte("../../etc/shadow"))
	assert.False(t, result.Allowed)
}

func TestInterceptRequest_AllowsSafeContent(t *testing.T) {
	result := InterceptRequest("/api/chat", []byte(`{"prompt":"Tell me about databases"}`))
	assert.True(t, result.Allowed)
	assert.Empty(t, result.Violations)
}
