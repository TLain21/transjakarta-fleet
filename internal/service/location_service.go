package service

import (
	"context"
	"fmt"
	"log"

	"transjakarta_fleet/internal/model"
	"transjakarta_fleet/internal/repository"
)

// LocationService orchestrates storing vehicle locations and triggering
// geofence checks.
type LocationService struct {
	repo     *repository.VehicleRepository
	geofence *GeofenceService
}

// NewLocationService creates a service that writes locations to the database
// and forwards them to the geofence engine.
func NewLocationService(repo *repository.VehicleRepository, geofence *GeofenceService) *LocationService {
	return &LocationService{repo: repo, geofence: geofence}
}

// ProcessLocation validates, persists, and geofence-checks a single location reading.
func (s *LocationService) ProcessLocation(ctx context.Context, loc *model.VehicleLocation) error {
	// ---- Validation ----
	if loc.VehicleID == "" {
		return fmt.Errorf("vehicle_id is required")
	}
	if loc.Latitude < -90 || loc.Latitude > 90 {
		return fmt.Errorf("invalid latitude: %f", loc.Latitude)
	}
	if loc.Longitude < -180 || loc.Longitude > 180 {
		return fmt.Errorf("invalid longitude: %f", loc.Longitude)
	}
	if loc.Timestamp <= 0 {
		return fmt.Errorf("invalid timestamp: %d", loc.Timestamp)
	}

	// ---- Persist to PostgreSQL ----
	if err := s.repo.InsertLocation(ctx, loc); err != nil {
		return fmt.Errorf("insert location: %w", err)
	}

	log.Printf("📍 Stored location for vehicle %s: (%.4f, %.4f)",
		loc.VehicleID, loc.Latitude, loc.Longitude)

	// ---- Geofence check ----
	s.geofence.CheckAndNotify(ctx, loc)

	return nil
}

// GetLatestLocation returns the most recent stored location for a vehicle.
func (s *LocationService) GetLatestLocation(ctx context.Context, vehicleID string) (*model.VehicleLocation, error) {
	return s.repo.GetLatestLocation(ctx, vehicleID)
}

// GetLocationHistory returns stored locations within a unix-timestamp range.
func (s *LocationService) GetLocationHistory(ctx context.Context, vehicleID string, start, end int64) ([]model.VehicleLocation, error) {
	return s.repo.GetLocationHistory(ctx, vehicleID, start, end)
}
