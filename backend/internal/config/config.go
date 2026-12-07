package config

import (
	"net"
	"os"
)

// Config holds runtime configuration for the Go backend server.
type Config struct {
	Addr      string
	DBPath    string
	JWTSecret string
	StaticDir string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		Addr:      resolveAddr(),
		DBPath:    getEnv("DB_PATH", "./data/shoira.db"),
		JWTSecret: getEnv("JWT_SECRET", "shoira-dev-secret-change-in-production"),
		StaticDir: getEnv("STATIC_DIR", "../frontend/dist"),
	}
}

func resolveAddr() string {
	if addr := os.Getenv("APP_ADDR"); addr != "" {
		return addr
	}
	if port := os.Getenv("PORT"); port != "" {
		ip := os.Getenv("IP")
		if ip == "" {
			ip = os.Getenv("HOST")
		}
		return net.JoinHostPort(ip, port)
	}
	return ":8080"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
