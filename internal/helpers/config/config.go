package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	CSRFKey     string
	Env         string // "development" or "production"
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://blog:blog@localhost:5432/blog?sslmode=disable"),
		CSRFKey:     getEnv("CSRF_KEY", "32-byte-long-auth-key-goes-here!"),
		Env:         getEnv("APP_ENV", "development"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
