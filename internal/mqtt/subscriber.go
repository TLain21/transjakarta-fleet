package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	pahomqtt "github.com/eclipse/paho.mqtt.golang"

	"transjakarta_fleet/internal/model"
	"transjakarta_fleet/internal/service"
)

// Subscriber listens on the MQTT vehicle-location topic and forwards
// parsed payloads to the location service.
type Subscriber struct {
	client pahomqtt.Client
	locSvc *service.LocationService
}

// NewSubscriber connects to the MQTT broker with automatic reconnect.
func NewSubscriber(broker string, locSvc *service.LocationService) (*Subscriber, error) {
	opts := pahomqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID("fleet-backend").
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
		return nil, fmt.Errorf("failed to connect to MQTT broker at %s", broker)
	}

	return &Subscriber{client: client, locSvc: locSvc}, nil
}

// Subscribe starts listening on /fleet/vehicle/+/location (single-level wildcard).
func (s *Subscriber) Subscribe() error {
	topic := "/fleet/vehicle/+/location"
	token := s.client.Subscribe(topic, 1, s.handleMessage)
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("subscribe to %s: %w", topic, token.Error())
	}
	log.Printf("✅ Subscribed to MQTT topic: %s", topic)
	return nil
}

// handleMessage is the per-message callback invoked by the Paho client.
func (s *Subscriber) handleMessage(_ pahomqtt.Client, msg pahomqtt.Message) {
	var loc model.VehicleLocation
	if err := json.Unmarshal(msg.Payload(), &loc); err != nil {
		log.Printf("Invalid MQTT payload on %s: %v", msg.Topic(), err)
		return
	}

	ctx := context.Background()
	if err := s.locSvc.ProcessLocation(ctx, &loc); err != nil {
		log.Printf("Failed to process location from MQTT: %v", err)
	}
}

// Close disconnects the MQTT client gracefully.
func (s *Subscriber) Close() {
	s.client.Disconnect(250)
}
