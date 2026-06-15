package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr          string
	Token         string
	CORSOrigins   []string
	MaxBody       int64
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
}

func Load() Config {
	token := os.Getenv("DEVCACHE_TOKEN")
	corsOrigins := parseCORSOrigins(os.Getenv("DEVCACHE_CORS_ORIGINS"), token != "")

	return Config{
		Addr:         envOr("DEVCACHE_ADDR", ":8080"),
		Token:        token,
		CORSOrigins:  corsOrigins,
		MaxBody:      envInt64Or("DEVCACHE_MAX_BODY", 1048576),
		ReadTimeout:  envDurationOr("DEVCACHE_READ_TIMEOUT", 10*time.Second),
		WriteTimeout: envDurationOr("DEVCACHE_WRITE_TIMEOUT", 10*time.Second),
	}
}

func parseCORSOrigins(raw string, authEnabled bool) []string {
	if raw == "" {
		if authEnabled {
			return nil
		}
		return []string{"*"}
	}
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt64Or(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

func envDurationOr(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
