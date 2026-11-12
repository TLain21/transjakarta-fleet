package model

// VehicleLocation represents a single GPS reading from a vehicle.
type VehicleLocation struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// GeofenceEvent is the message published to RabbitMQ when a vehicle enters a geofence.
type GeofenceEvent struct {
	VehicleID string           `json:"vehicle_id"`
	Event     string           `json:"event"`
	Location  GeofenceLocation `json:"location"`
	Timestamp int64            `json:"timestamp"`
}

// GeofenceLocation is the lat/lng pair embedded in a GeofenceEvent.
type GeofenceLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Geofence defines a circular zone around a point of interest.
type Geofence struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusM   float64 `json:"radius_m"`
}

// GeofenceConfig is the top-level wrapper for the geofences JSON file.
type GeofenceConfig struct {
	Geofences []Geofence `json:"geofences"`
}
