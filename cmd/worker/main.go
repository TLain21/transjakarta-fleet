package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"transjakarta_fleet/internal/config"
	"transjakarta_fleet/internal/model"
	"transjakarta_fleet/internal/rabbitmq"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	cfg := config.Load()

	consumer, err := rabbitmq.NewConsumer(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("RabbitMQ consumer: %v", err)
	}
	defer consumer.Close()

	log.Println("🔔 Geofence worker started — waiting for events on queue 'geofence_alerts'…")

	go func() {
		if err := consumer.Consume(handleEvent); err != nil {
			log.Fatalf("Consumer error: %v", err)
		}
	}()

	// Block until interrupt
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Worker stopped")
}

func handleEvent(body []byte) {
	var event model.GeofenceEvent
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("Failed to unmarshal event: %v", err)
		return
	}

	log.Printf("🚨 GEOFENCE ALERT: Vehicle %s entered geofence at (%.4f, %.4f) | timestamp=%d",
		event.VehicleID,
		event.Location.Latitude,
		event.Location.Longitude,
		event.Timestamp,
	)
}
