package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"transjakarta_fleet/internal/config"
	"transjakarta_fleet/internal/handler"
	mqttclient "transjakarta_fleet/internal/mqtt"
	"transjakarta_fleet/internal/rabbitmq"
	"transjakarta_fleet/internal/repository"
	"transjakarta_fleet/internal/service"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	cfg := config.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ----------------------------------------------------------------
	// PostgreSQL
	// ----------------------------------------------------------------
	pool, err := connectPostgres(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("PostgreSQL: %v", err)
	}
	defer pool.Close()
	log.Println("✅ Connected to PostgreSQL")

	if err := runMigrations(ctx, pool); err != nil {
		log.Fatalf("Migrations: %v", err)
	}

	// ----------------------------------------------------------------
	// RabbitMQ producer
	// ----------------------------------------------------------------
	producer, err := rabbitmq.NewProducer(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("RabbitMQ: %v", err)
	}
	defer producer.Close()
	log.Println("✅ Connected to RabbitMQ")

	// ----------------------------------------------------------------
	// Services
	// ----------------------------------------------------------------
	repo := repository.NewVehicleRepository(pool)

	geofenceSvc, err := service.NewGeofenceService(producer, cfg.GeofencePath)
	if err != nil {
		log.Fatalf("Geofence service: %v", err)
	}

	locSvc := service.NewLocationService(repo, geofenceSvc)

	// ----------------------------------------------------------------
	// MQTT subscriber
	// ----------------------------------------------------------------
	mqttSub, err := mqttclient.NewSubscriber(cfg.MQTTBroker, locSvc)
	if err != nil {
		log.Fatalf("MQTT: %v", err)
	}
	defer mqttSub.Close()

	if err := mqttSub.Subscribe(); err != nil {
		log.Fatalf("MQTT subscribe: %v", err)
	}
	log.Println("✅ Connected to MQTT broker")

	// ----------------------------------------------------------------
	// REST API (Gin)
	// ----------------------------------------------------------------
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	vehicleHandler := handler.NewVehicleHandler(locSvc)
	vehicleHandler.RegisterRoutes(router)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	srv := &http.Server{
		Addr:    ":" + cfg.APIPort,
		Handler: router,
	}

	go func() {
		log.Printf("🚀 API server listening on :%s", cfg.APIPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server: %v", err)
		}
	}()

	// ----------------------------------------------------------------
	// Graceful shutdown
	// ----------------------------------------------------------------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down…")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}

// connectPostgres retries connection to PostgreSQL to tolerate container startup order.
func connectPostgres(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var pool *pgxpool.Pool
	var err error

	for i := 0; i < 30; i++ {
		pool, err = pgxpool.New(ctx, dsn)
		if err == nil {
			if pingErr := pool.Ping(ctx); pingErr == nil {
				return pool, nil
			}
			pool.Close()
		}
		log.Printf("PostgreSQL not ready, retrying in 2s… (%d/30)", i+1)
		time.Sleep(2 * time.Second)
	}
	return nil, err
}

// runMigrations creates the vehicle_locations table and indices if they don't exist.
func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS vehicle_locations (
			id          SERIAL PRIMARY KEY,
			vehicle_id  VARCHAR(20)      NOT NULL,
			latitude    DOUBLE PRECISION NOT NULL,
			longitude   DOUBLE PRECISION NOT NULL,
			timestamp   TIMESTAMPTZ      NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_vehicle_locations_vehicle_id
			ON vehicle_locations (vehicle_id);
		CREATE INDEX IF NOT EXISTS idx_vehicle_locations_timestamp
			ON vehicle_locations (timestamp);
		CREATE INDEX IF NOT EXISTS idx_vehicle_locations_vehicle_ts
			ON vehicle_locations (vehicle_id, timestamp DESC);
	`)
	if err != nil {
		return err
	}
	log.Println("✅ Database migrations applied")
	return nil
}
