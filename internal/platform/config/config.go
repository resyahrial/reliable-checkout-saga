package config

import "os"

type Config struct {
	ServiceName string
	Environment string
	DatabaseURL string
}

func Load() Config {
	return Config{
		ServiceName: getenv("CHECKOUT_SERVICE_NAME", "checkoutd"),
		Environment: getenv("CHECKOUT_ENV", "development"),
		DatabaseURL: getenv("CHECKOUT_DATABASE_URL", "postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable"),
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
