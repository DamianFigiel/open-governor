package proxy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveProviderURL_OpenAI(t *testing.T) {
	u, err := ResolveProviderURL("openai", "/v1/proxy/chat")
	require.NoError(t, err)
	assert.Equal(t, "https://api.openai.com/v1/chat/completions", u.String())
}

func TestResolveProviderURL_Anthropic(t *testing.T) {
	u, err := ResolveProviderURL("anthropic", "/v1/proxy/chat")
	require.NoError(t, err)
	assert.Equal(t, "https://api.anthropic.com/v1/messages", u.String())
}

func TestResolveProviderURL_Google(t *testing.T) {
	u, err := ResolveProviderURL("google", "/v1/proxy/chat")
	require.NoError(t, err)
	assert.Contains(t, u.String(), "generativelanguage.googleapis.com")
}

func TestResolveProviderURL_XAI(t *testing.T) {
	u, err := ResolveProviderURL("xai", "/v1/proxy/chat")
	require.NoError(t, err)
	assert.Equal(t, "https://api.x.ai/v1/chat/completions", u.String())
}

func TestResolveProviderURL_Unknown(t *testing.T) {
	_, err := ResolveProviderURL("unknown-provider", "/v1/proxy/chat")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown provider")
}

func TestIsKnownProvider(t *testing.T) {
	assert.True(t, IsKnownProvider("openai"))
	assert.True(t, IsKnownProvider("anthropic"))
	assert.True(t, IsKnownProvider("google"))
	assert.True(t, IsKnownProvider("xai"))
	assert.True(t, IsKnownProvider("OpenAI"))
	assert.True(t, IsKnownProvider("XAI"))
	assert.False(t, IsKnownProvider("unknown"))
	assert.False(t, IsKnownProvider(""))
}

func TestResolveProviderURL_EmbeddingsOpenAI(t *testing.T) {
	u, err := ResolveProviderURL("openai", "/v1/proxy/embeddings")
	require.NoError(t, err)
	assert.Equal(t, "https://api.openai.com/v1/embeddings", u.String())
}
