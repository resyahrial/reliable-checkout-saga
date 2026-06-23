package config

import "os"

type Config struct {
	ServiceName    string
	Environment    string
	MetricsAddress string
	OTLPEndpoint   string
	OTLPInsecure   bool
}

func Load() Config {
	return Config{
		ServiceName:    getenv("CHECKOUT_SERVICE_NAME", "checkoutd"),
		Environment:    getenv("CHECKOUT_ENV", "development"),
		MetricsAddress: getenv("CHECKOUT_METRICS_ADDRESS", ":9090"),
		OTLPEndpoint:   getenv("CHECKOUT_OTLP_ENDPOINT", "localhost:4318"),
		OTLPInsecure:   getenv("CHECKOUT_OTLP_INSECURE", "true") == "true",
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
