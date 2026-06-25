package config

import "os"

type Config struct {
	DatabaseURL   string
	ServerAddress string
}

func Load() *Config {
	return &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://tracker:tracker@localhost:5432/tasktracker?sslmode=disable"),
		ServerAddress: getEnv("SERVER_ADDRESS", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
