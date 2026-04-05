package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port       int
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	JWTSecret  string
	SlotWindow int // days ahead to generate slots
}

func Load() *Config {
	return &Config{
		Port:       envInt("PORT", 8080),
		DBHost:     env("DB_HOST", "postgres"),
		DBPort:     envInt("DB_PORT", 5432),
		DBUser:     env("DB_USER", "postgres"),
		DBPassword: env("DB_PASSWORD", "postgres"),
		DBName:     env("DB_NAME", "booking"),
		DBSSLMode:  env("DB_SSLMODE", "disable"),
		JWTSecret:  env("JWT_SECRET", "super-secret-key-for-test"),
		SlotWindow: envInt("SLOT_WINDOW_DAYS", 30),
	}
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
