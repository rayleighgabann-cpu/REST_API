package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DbPswd    string
	JwtSecret string
}

func (c *Config) Load() {
	err := godotenv.Load()
	if err != nil {
		slog.Warn("env file not found, using system environment", "error", err)
	}
	db := os.Getenv("POSTGRES_PASSWORD")
	if db == "" {
		slog.Error("missing required environment variable", "var", "POSTGRES_PASSWORD")
		os.Exit(1)
	}
	c.DbPswd = db
	jw := os.Getenv("JWT_SECRET")
	if jw == "" {
		slog.Error("missing required environment variable", "var", "JWT_SECRET")
		os.Exit(1)
	}
	c.JwtSecret = jw
	slog.Info("configuration loaded")
}
func Newconfig() *Config {
	c := &Config{}
	c.Load()
	return c
}
