package proxy

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type ProviderConfig struct {
	BaseURL    string
	ChatPath   string
	AuthHeader string
	AuthPrefix string
}

var providers = map[string]ProviderConfig{
	"openai": {
		BaseURL:    "https://api.openai.com",
		ChatPath:   "/v1/chat/completions",
		AuthHeader: "Authorization",
		AuthPrefix: "Bearer ",
	},
	"anthropic": {
		BaseURL:    "https://api.anthropic.com",
		ChatPath:   "/v1/messages",
		AuthHeader: "x-api-key",
		AuthPrefix: "",
	},
	"google": {
		BaseURL:    "https://generativelanguage.googleapis.com",
		ChatPath:   "/v1beta/models/{model}:generateContent",
		AuthHeader: "x-goog-api-key",
		AuthPrefix: "",
	},
	"xai": {
		BaseURL:    "https://api.x.ai",
		ChatPath:   "/v1/chat/completions",
		AuthHeader: "Authorization",
		AuthPrefix: "Bearer ",
	},
}

func ResolveProviderURL(provider, proxyPath string) (*url.URL, error) {
	pc, ok := providers[strings.ToLower(provider)]
	if !ok {
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}

	targetPath := pc.ChatPath
	if strings.HasSuffix(proxyPath, "/completions") || strings.HasSuffix(proxyPath, "/chat") {
		targetPath = pc.ChatPath
	} else if strings.HasSuffix(proxyPath, "/embeddings") {
		if provider == "openai" {
			targetPath = "/v1/embeddings"
		}
	}

	return url.Parse(pc.BaseURL + targetPath)
}

func InjectProviderAuth(r *http.Request, provider, apiKey string) {
	pc, ok := providers[strings.ToLower(provider)]
	if !ok || apiKey == "" {
		return
	}

	r.Header.Set(pc.AuthHeader, pc.AuthPrefix+apiKey)

	if strings.ToLower(provider) == "anthropic" {
		r.Header.Set("anthropic-version", "2023-06-01")
		r.Header.Set("Content-Type", "application/json")
	}

	r.Header.Del("X-Governor-Passport")
	r.Header.Del("X-Governor-Target")
	r.Header.Del("X-Governor-Provider")
	r.Header.Del("X-Governor-Model")
}

func IsKnownProvider(provider string) bool {
	_, ok := providers[strings.ToLower(provider)]
	return ok
}
