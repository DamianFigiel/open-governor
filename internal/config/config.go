package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env string

	PostgresDSN   string
	ClickHouseURL string
	RedisAddr     string
	RedisPassword string
	NatsURL       string

	ProxyPort    int
	APIPort      int
	RegistryPort int
	AuditPort    int

	JWTSecret            string
	CredentialEncryptKey string
	LogLevel             string

	OpenAIAPIKey    string
	AnthropicAPIKey string
	GoogleAPIKey    string
	XAIAPIKey       string
}

func Load() *Config {
	return &Config{
		Env: getEnv("GOVERNOR_ENV", "dev"),

		PostgresDSN: buildPostgresDSN(),
		ClickHouseURL: getEnv("CLICKHOUSE_HOST", "localhost") + ":" +
			getEnv("CLICKHOUSE_HTTP_PORT", "8123"),
		RedisAddr:     getEnv("REDIS_HOST", "localhost") + ":" + getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		NatsURL:       getEnv("NATS_URL", "nats://localhost:4222"),

		ProxyPort:    getEnvInt("PROXY_PORT", 8080),
		APIPort:      getEnvInt("API_PORT", 8081),
		RegistryPort: getEnvInt("REGISTRY_PORT", 8082),
		AuditPort:    getEnvInt("AUDIT_PORT", 8083),

		JWTSecret:            getEnv("JWT_SECRET", "change-me-in-production"),
		CredentialEncryptKey: getEnv("CREDENTIAL_ENCRYPTION_KEY", "change-me-32-bytes-for-aes256!!"),
		LogLevel:             getEnv("LOG_LEVEL", "debug"),

		OpenAIAPIKey:    getEnv("OPENAI_API_KEY", ""),
		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		GoogleAPIKey:    getEnv("GOOGLE_API_KEY", ""),
		XAIAPIKey:       getEnv("XAI_API_KEY", ""),
	}
}

func (c *Config) Validate() error {
	if c.Env == "production" || c.Env == "prod" {
		var missing []string
		if c.JWTSecret == "change-me-in-production" || c.JWTSecret == "" {
			missing = append(missing, "JWT_SECRET")
		}
		if c.CredentialEncryptKey == "change-me-32-bytes-for-aes256!!" || c.CredentialEncryptKey == "" {
			missing = append(missing, "CREDENTIAL_ENCRYPTION_KEY")
		}
		if c.PostgresDSN == "" {
			missing = append(missing, "POSTGRES_HOST")
		}
		if len(missing) > 0 {
			return fmt.Errorf("production requires these env vars: %s", strings.Join(missing, ", "))
		}
	}
	if c.ProxyPort < 1 || c.ProxyPort > 65535 {
		return fmt.Errorf("PROXY_PORT must be 1-65535, got %d", c.ProxyPort)
	}
	if c.APIPort < 1 || c.APIPort > 65535 {
		return fmt.Errorf("API_PORT must be 1-65535, got %d", c.APIPort)
	}
	if c.RegistryPort < 1 || c.RegistryPort > 65535 {
		return fmt.Errorf("REGISTRY_PORT must be 1-65535, got %d", c.RegistryPort)
	}
	return nil
}

func (c *Config) GetProviderKey(provider string) string {
	switch strings.ToLower(provider) {
	case "openai":
		return c.OpenAIAPIKey
	case "anthropic":
		return c.AnthropicAPIKey
	case "google":
		return c.GoogleAPIKey
	case "xai":
		return c.XAIAPIKey
	default:
		return ""
	}
}

func buildPostgresDSN() string {
	host := getEnv("POSTGRES_HOST", "localhost")
	port := getEnv("POSTGRES_PORT", "5432")
	user := getEnv("POSTGRES_USER", "governor")
	password := getEnv("POSTGRES_PASSWORD", "governor_secret")
	db := getEnv("POSTGRES_DB", "open_governor")
	return "postgres://" + user + ":" + password + "@" + host + ":" + port + "/" + db + "?sslmode=disable"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
