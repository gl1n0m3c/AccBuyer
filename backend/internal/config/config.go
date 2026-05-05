package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr           string
	DatabaseURL    string
	CORSOrigins    []string
	SessionDays    int
	CookieSecure   bool
	MigrationsPath string
}

func Load() Config {
	origins := strings.Split(os.Getenv("CORS_ORIGINS"), ",")
	if len(origins) == 1 && strings.TrimSpace(origins[0]) == "" {
		origins = []string{"http://localhost:5173", "http://localhost:3000"}
	}
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	days := 7
	if v := os.Getenv("SESSION_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	mig := os.Getenv("MIGRATIONS_PATH")
	if mig == "" {
		mig = "migrations"
	}
	return Config{
		Addr:           env("ADDR", ":8080"),
		DatabaseURL:    env("DATABASE_URL", "postgres://accbuyer:accbuyer@localhost:5433/accbuyer?sslmode=disable"),
		CORSOrigins:    origins,
		SessionDays:    days,
		CookieSecure:   os.Getenv("COOKIE_SECURE") == "true",
		MigrationsPath: mig,
	}
}

func (c Config) SessionTTL() time.Duration {
	return time.Duration(c.SessionDays) * 24 * time.Hour
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
