package config

import "os"

type Config struct {
	ServiceName string
	Environment string
}

func Load() Config {
	return Config{
		ServiceName: getenv("CHECKOUT_SERVICE_NAME", "checkoutd"),
		Environment: getenv("CHECKOUT_ENV", "development"),
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
