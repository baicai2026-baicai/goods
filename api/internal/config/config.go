package config

import (
	"os"
	"strconv"
)

// Config holds runtime configuration for the OpenGoods API server.
// Values are read from environment variables with sensible defaults so the
// server can boot in a local Docker Compose setup without extra configuration.
type Config struct {
	Addr        string
	DatabaseURL string
	RedisURL    string
	// RateLimit is the per-client request/second allowance; <=0 disables limiting.
	RateLimit float64
	// RateBurst is the per-client burst capacity.
	RateBurst float64
}

// Load reads configuration from the environment.
func Load() Config {
	return Config{
		Addr:        getenv("OPENGOODS_ADDR", ":8080"),
		DatabaseURL: getenv("OPENGOODS_DATABASE_URL", "postgres://opengoods:opengoods@localhost:5432/opengoods?sslmode=disable"),
		RedisURL:    getenv("OPENGOODS_REDIS_URL", "redis://localhost:6379/0"),
		RateLimit:   getenvFloat("OPENGOODS_RATE_LIMIT", 20),
		RateBurst:   getenvFloat("OPENGOODS_RATE_BURST", 40),
	}
}

func getenvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
