package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"

	"transjakarta_fleet/internal/config"
)

// locationPayload matches the expected MQTT JSON schema.
type locationPayload struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

// waypoint is a lat/lng pair on a route.
type waypoint struct{ Lat, Lng float64 }

// Simplified Transjakarta Corridor 1: Blok M → Kota
var corridor = []waypoint{
	{-6.2444, 106.7972}, // Halte Blok M
	{-6.2300, 106.8050},
	{-6.2088, 106.8456},
	{-6.1952, 106.8231}, // Halte Bundaran HI
	{-6.1850, 106.8250},
	{-6.1754, 106.8272}, // Halte Monas
	{-6.1665, 106.8138}, // Halte Harmoni
	{-6.1520, 106.8135},
	{-6.1378, 106.8131}, // Halte Kota
}

type vehicle struct {
	ID          string
	waypointIdx int
	forward     bool
	lat, lng    float64
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	cfg := config.Load()

	// ---- Connect to MQTT broker ----
	opts := pahomqtt.NewClientOptions().
		AddBroker(cfg.MQTTBroker).
		SetClientID("fleet-publisher").
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second)

	client := pahomqtt.NewClient(opts)

	for i := 0; i < 30; i++ {
		token := client.Connect()
		token.Wait()
		if token.Error() == nil {
			break
		}
		log.Printf("MQTT broker not ready, retrying in 2s… (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}
	if !client.IsConnected() {
		log.Fatal("Failed to connect to MQTT broker")
	}
	defer client.Disconnect(250)
	log.Println("✅ Publisher connected to MQTT broker")

	// ---- Initialise mock vehicles ----
	vehicles := []*vehicle{
		{ID: "B1234XYZ", waypointIdx: 0, forward: true},
		{ID: "B5678ABC", waypointIdx: 3, forward: true},
		{ID: "B9012DEF", waypointIdx: 6, forward: false},
	}
	for _, v := range vehicles {
		wp := corridor[v.waypointIdx]
		v.lat, v.lng = wp.Lat, wp.Lng
	}

	// ---- Publish loop — every 2 seconds ----
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	log.Println("📡 Publishing vehicle locations every 2 seconds…")

	for range ticker.C {
		for _, v := range vehicles {
			moveVehicle(v)

			payload := locationPayload{
				VehicleID: v.ID,
				Latitude:  v.lat,
				Longitude: v.lng,
				Timestamp: time.Now().Unix(),
			}

			data, err := json.Marshal(payload)
			if err != nil {
				log.Printf("marshal error: %v", err)
				continue
			}

			topic := fmt.Sprintf("/fleet/vehicle/%s/location", v.ID)
			token := client.Publish(topic, 1, false, data)
			token.Wait()
			if token.Error() != nil {
				log.Printf("publish error: %v", token.Error())
			} else {
				log.Printf("📍 %s → (%.4f, %.4f)", v.ID, v.lat, v.lng)
			}
		}
	}
}

// moveVehicle advances the vehicle ~200 m towards the next waypoint,
// reversing direction at the ends of the corridor.
func moveVehicle(v *vehicle) {
	var targetIdx int
	if v.forward {
		targetIdx = v.waypointIdx + 1
		if targetIdx >= len(corridor) {
			v.forward = false
			targetIdx = v.waypointIdx - 1
		}
	} else {
		targetIdx = v.waypointIdx - 1
		if targetIdx < 0 {
			v.forward = true
			targetIdx = v.waypointIdx + 1
		}
	}

	target := corridor[targetIdx]
	dLat := target.Lat - v.lat
	dLng := target.Lng - v.lng
	dist := math.Sqrt(dLat*dLat + dLng*dLng)

	const step = 0.002 // roughly 200 m in degrees at Jakarta's latitude
	if dist < step {
		v.lat, v.lng = target.Lat, target.Lng
		v.waypointIdx = targetIdx
	} else {
		v.lat += (dLat / dist) * step
		v.lng += (dLng / dist) * step
	}

	// Small GPS jitter
	v.lat += (rand.Float64() - 0.5) * 0.0001
	v.lng += (rand.Float64() - 0.5) * 0.0001
}
