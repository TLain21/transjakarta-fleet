package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"transjakarta_fleet/internal/model"
)

// VehicleRepository handles all PostgreSQL operations for vehicle locations.
type VehicleRepository struct {
	pool *pgxpool.Pool
}

// NewVehicleRepository creates a new repository backed by the given connection pool.
func NewVehicleRepository(pool *pgxpool.Pool) *VehicleRepository {
	return &VehicleRepository{pool: pool}
}

// InsertLocation stores a new vehicle location record.
func (r *VehicleRepository) InsertLocation(ctx context.Context, loc *model.VehicleLocation) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO vehicle_locations (vehicle_id, latitude, longitude, timestamp)
		 VALUES ($1, $2, $3, to_timestamp($4))`,
		loc.VehicleID, loc.Latitude, loc.Longitude, loc.Timestamp,
	)
	return err
}

// GetLatestLocation returns the most recent location for a given vehicle.
func (r *VehicleRepository) GetLatestLocation(ctx context.Context, vehicleID string) (*model.VehicleLocation, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT vehicle_id, latitude, longitude, EXTRACT(EPOCH FROM timestamp)::bigint
		 FROM vehicle_locations
		 WHERE vehicle_id = $1
		 ORDER BY timestamp DESC
		 LIMIT 1`,
		vehicleID,
	)

	var loc model.VehicleLocation
	if err := row.Scan(&loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
		return nil, err
	}
	return &loc, nil
}

// GetLocationHistory returns all locations for a vehicle within [start, end] (unix timestamps).
func (r *VehicleRepository) GetLocationHistory(ctx context.Context, vehicleID string, start, end int64) ([]model.VehicleLocation, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT vehicle_id, latitude, longitude, EXTRACT(EPOCH FROM timestamp)::bigint
		 FROM vehicle_locations
		 WHERE vehicle_id = $1
		   AND timestamp >= to_timestamp($2)
		   AND timestamp <= to_timestamp($3)
		 ORDER BY timestamp ASC`,
		vehicleID, start, end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []model.VehicleLocation
	for rows.Next() {
		var loc model.VehicleLocation
		if err := rows.Scan(&loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
			return nil, err
		}
		locations = append(locations, loc)
	}
	return locations, rows.Err()
}
