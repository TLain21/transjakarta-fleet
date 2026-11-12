# Transjakarta Fleet Management System

Layanan backend untuk sistem manajemen armada Transjakarta yang menerima data lokasi kendaraan melalui MQTT, menyimpannya ke PostgreSQL, menyediakan REST API, dan memicu event geofence melalui RabbitMQ.

## Arsitektur

```
                     ┌─────────────┐
                     │  Publisher   │  (mock data, setiap 2 detik)
                     └──────┬──────┘
                            │ MQTT pub
                            ▼
┌───────────────────────────────────────────────────────┐
│                   Eclipse Mosquitto                    │
│              /fleet/vehicle/{id}/location               │
└───────────────────────────┬───────────────────────────┘
                            │ MQTT sub
                            ▼
┌───────────────────────────────────────────────────────┐
│                    Go Backend Server                    │
│  ┌──────────┐  ┌──────────────┐  ┌────────────────┐  │
│  │ REST API │  │ MQTT Handler │  │ Geofence Engine│  │
│  │ (Gin)    │  │              │  │ (Haversine 50m)│  │
│  └────┬─────┘  └──────┬───────┘  └───────┬────────┘  │
│       │               │                  │            │
│       │      ┌────────▼────────┐         │            │
│       │      │ Location Service│◄────────┘            │
│       │      └────────┬────────┘                      │
│       │               │                               │
└───────┼───────────────┼───────────────────────────────┘
        │               │                         │
        ▼               ▼                         ▼
  ┌──────────┐   ┌────────────┐           ┌──────────┐
  │PostgreSQL│   │ PostgreSQL │           │ RabbitMQ │
  │  (READ)  │   │  (WRITE)   │           │fleet.events│
  └──────────┘   └────────────┘           └────┬─────┘
                                               │
                                               ▼
                                        ┌──────────┐
                                        │  Worker  │
                                        │(Consumer)│
                                        └──────────┘
```

## Teknologi

| Komponen | Teknologi |
|----------|-----------|
| Backend | Go (Golang) |
| HTTP Framework | Gin |
| MQTT Broker | Eclipse Mosquitto 2 |
| Database | PostgreSQL 16 |
| Message Broker | RabbitMQ 3 (management) |
| Containerisation | Docker & Docker Compose |

## Prasyarat

- [Docker](https://docs.docker.com/get-docker/) ≥ 20.10
- [Docker Compose](https://docs.docker.com/compose/install/) ≥ 2.0

## Cara Menjalankan

### 1. Clone repository

```bash
git clone https://github.com/<username>/transjakarta_fleet.git
cd transjakarta_fleet
```

### 2. Jalankan seluruh sistem

```bash
docker compose up --build
```

Perintah ini akan menjalankan **6 container**:

| Container | Port | Deskripsi |
|-----------|------|-----------|
| `mosquitto` | 1883 | MQTT Broker |
| `postgres` | 5432 | Database |
| `rabbitmq` | 5672, 15672 | Message Broker (management UI di :15672) |
| `fleet-server` | 8080 | Backend API + MQTT Subscriber + Geofence |
| `fleet-worker` | — | RabbitMQ Consumer (geofence alerts) |
| `fleet-publisher` | — | Mock data publisher (setiap 2 detik) |

### 3. Tunggu sampai semua service siap

Cek log untuk memastikan semua terhubung:

```bash
docker compose logs -f server
```

Anda akan melihat:
```
✅ Connected to PostgreSQL
✅ Database migrations applied
✅ Connected to RabbitMQ
✅ Connected to MQTT broker
🚀 API server listening on :8080
```

## API Endpoints

### Health Check

```bash
curl http://localhost:8080/health
```

Response:
```json
{"status": "ok"}
```

### Mendapatkan Lokasi Terakhir Kendaraan

```bash
curl http://localhost:8080/vehicles/B1234XYZ/location
```

Response:
```json
{
  "vehicle_id": "B1234XYZ",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "timestamp": 1715003456
}
```

### Mendapatkan Riwayat Lokasi

```bash
curl "http://localhost:8080/vehicles/B1234XYZ/history?start=1715000000&end=1999999999"
```

Response:
```json
[
  {
    "vehicle_id": "B1234XYZ",
    "latitude": -6.2444,
    "longitude": 106.7972,
    "timestamp": 1715003450
  },
  {
    "vehicle_id": "B1234XYZ",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "timestamp": 1715003456
  }
]
```

## Pengujian

### 1. Verifikasi Data MQTT Diterima

```bash
docker compose logs -f publisher
```

Anda akan melihat data dikirim setiap 2 detik:
```
📍 B1234XYZ → (-6.2444, 106.7972)
📍 B5678ABC → (-6.1952, 106.8231)
📍 B9012DEF → (-6.1665, 106.8138)
```

### 2. Verifikasi Data Tersimpan di PostgreSQL

```bash
docker compose exec postgres psql -U fleet -d fleet -c \
  "SELECT * FROM vehicle_locations ORDER BY timestamp DESC LIMIT 5;"
```

### 3. Verifikasi API

```bash
# Lokasi terakhir
curl http://localhost:8080/vehicles/B1234XYZ/location

# Riwayat lokasi
curl "http://localhost:8080/vehicles/B1234XYZ/history?start=0&end=9999999999"
```

### 4. Verifikasi Geofence Event di RabbitMQ

```bash
docker compose logs -f worker
```

Ketika kendaraan memasuki radius 50m dari halte, Anda akan melihat:
```
🚨 GEOFENCE ALERT: Vehicle B1234XYZ entered geofence at (-6.2444, 106.7972) | timestamp=1715003456
```

Anda juga bisa mengecek melalui RabbitMQ Management UI di [http://localhost:15672](http://localhost:15672) (login: guest/guest).

### 5. Postman Collection

Import file `postman/Transjakarta_Fleet_API.postman_collection.json` ke Postman untuk menguji semua endpoint.

## Konfigurasi Geofence

Titik-titik geofence didefinisikan di `config/geofences.json`:

| Halte | Latitude | Longitude | Radius |
|-------|----------|-----------|--------|
| Bundaran HI | -6.1952 | 106.8231 | 50m |
| Harmoni | -6.1665 | 106.8138 | 50m |
| Blok M | -6.2444 | 106.7972 | 50m |
| Kota | -6.1378 | 106.8131 | 50m |
| Monas | -6.1754 | 106.8272 | 50m |

## Kendaraan Mock

Publisher mengirim data untuk 3 kendaraan yang bergerak di sepanjang Koridor 1 (Blok M → Kota):

| Vehicle ID | Posisi Awal |
|-----------|-------------|
| B1234XYZ | Blok M |
| B5678ABC | Bundaran HI |
| B9012DEF | Harmoni |

## Menghentikan Sistem

```bash
docker compose down
```

Untuk menghapus semua data (volumes):

```bash
docker compose down -v
```

## Struktur Proyek

```
transjakarta_fleet/
├── cmd/
│   ├── server/          # Backend utama (API + MQTT + Geofence)
│   ├── worker/          # RabbitMQ consumer
│   └── publisher/       # Mock data publisher
├── internal/
│   ├── config/          # Environment config loader
│   ├── model/           # Data structs
│   ├── handler/         # Gin HTTP handlers
│   ├── repository/      # PostgreSQL data access
│   ├── service/         # Business logic
│   ├── mqtt/            # MQTT subscriber
│   └── rabbitmq/        # RabbitMQ producer & consumer
├── migrations/          # SQL schema
├── config/              # Geofence & Mosquitto config
├── postman/             # Postman collection
├── docker-compose.yml
├── Dockerfile
└── README.md
```
