package config

import "os"

// Config holds all application configuration loaded from environment variables.
type Config struct {
	MQTTBroker   string
	PostgresDSN  string
	RabbitMQURL  string
	APIPort      string
	GeofencePath string
}

// Load reads configuration from environment variables with sensible defaults
// for running inside Docker Compose.
func Load() *Config {
	return &Config{
		MQTTBroker:   getEnv("MQTT_BROKER", "tcp://mosquitto:1883"),
		PostgresDSN:  getEnv("POSTGRES_DSN", "postgres://fleet:fleet@postgres:5432/fleet?sslmode=disable"),
		RabbitMQURL:  getEnv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"),
		APIPort:      getEnv("API_PORT", "8080"),
		GeofencePath: getEnv("GEOFENCE_CONFIG", "config/geofences.json"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
