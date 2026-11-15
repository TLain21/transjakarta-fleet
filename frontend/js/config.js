// Dashboard dilayani oleh backend Go pada origin yang sama.
// Kosongkan API_BASE untuk menggunakan origin aktif (direkomendasikan).
export const API_BASE = "";

// ID ini mengikuti tiga kendaraan mock pada cmd/publisher/main.go.
// Backend saat ini belum memiliki endpoint GET /vehicles untuk daftar armada.
export const VEHICLES = [
  { id: "B1234XYZ", label: "Bus Koridor 1 · Unit 01" },
  { id: "B5678ABC", label: "Bus Koridor 1 · Unit 02" },
  { id: "B9012DEF", label: "Bus Koridor 1 · Unit 03" },
];

// Diselaraskan dengan config/geofences.json pada backend.
export const GEOFENCES = [
  { name: "Halte Bundaran HI", latitude: -6.1952, longitude: 106.8231, radius_m: 50 },
  { name: "Halte Harmoni", latitude: -6.1665, longitude: 106.8138, radius_m: 50 },
  { name: "Halte Blok M", latitude: -6.2444, longitude: 106.7972, radius_m: 50 },
  { name: "Halte Kota", latitude: -6.1378, longitude: 106.8131, radius_m: 50 },
  { name: "Halte Monas", latitude: -6.1754, longitude: 106.8272, radius_m: 50 },
];

export const POLL_INTERVAL_MS = 2500;
export const ACTIVE_WINDOW_SECONDS = 15;
