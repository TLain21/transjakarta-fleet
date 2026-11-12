package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"

	"transjakarta_fleet/internal/model"
	"transjakarta_fleet/internal/rabbitmq"
)

// GeofenceService checks incoming vehicle positions against configured
// geofence zones and publishes alerts to RabbitMQ.
type GeofenceService struct {
	producer  *rabbitmq.Producer
	geofences []model.Geofence
}

// NewGeofenceService loads geofence definitions from a JSON file and returns
// a ready-to-use service.
func NewGeofenceService(producer *rabbitmq.Producer, configPath string) (*GeofenceService, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read geofence config: %w", err)
	}

	var cfg model.GeofenceConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse geofence config: %w", err)
	}

	log.Printf("Loaded %d geofence zone(s)", len(cfg.Geofences))
	for _, gf := range cfg.Geofences {
		log.Printf("  • %s (%.4f, %.4f) radius %.0fm", gf.Name, gf.Latitude, gf.Longitude, gf.RadiusM)
	}

	return &GeofenceService{producer: producer, geofences: cfg.Geofences}, nil
}

// CheckAndNotify evaluates the vehicle location against every geofence.
// If the vehicle is within the radius, it publishes a geofence_entry event.
func (s *GeofenceService) CheckAndNotify(ctx context.Context, loc *model.VehicleLocation) {
	for _, gf := range s.geofences {
		dist := haversine(loc.Latitude, loc.Longitude, gf.Latitude, gf.Longitude)
		if dist <= gf.RadiusM {
			event := model.GeofenceEvent{
				VehicleID: loc.VehicleID,
				Event:     "geofence_entry",
				Location: model.GeofenceLocation{
					Latitude:  loc.Latitude,
					Longitude: loc.Longitude,
				},
				Timestamp: loc.Timestamp,
			}
			if err := s.producer.Publish(ctx, event); err != nil {
				log.Printf("Failed to publish geofence event: %v", err)
			} else {
				log.Printf("🚏 Geofence alert: vehicle %s entered '%s' (%.1f m away)",
					loc.VehicleID, gf.Name, dist)
			}
		}
	}
}

// haversine returns the great-circle distance in metres between two lat/lng points.
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusM = 6_371_000 // metres

	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusM * c
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}
