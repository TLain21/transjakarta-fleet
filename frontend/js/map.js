import { GEOFENCES } from "./config.js";

let map;
let vehicleMarkers = new Map();
let stopMarkers = [];
let geofenceCircles = [];
let historyLine;

const busIcon = (selected, active) => L.divIcon({
  className: "bus-map-icon",
  html: `<div class="bus-marker ${selected ? "selected" : ""} ${active ? "" : "offline"}"><i data-lucide="bus-front"></i></div>`,
  iconSize: [30, 30],
  iconAnchor: [15, 15],
});

const stopIcon = L.divIcon({
  className: "stop-map-icon",
  html: '<div class="stop-marker-map"></div>',
  iconSize: [12, 12],
  iconAnchor: [6, 6],
});

export function initMap(onVehicleClick) {
  if (!window.L) throw new Error("Leaflet belum berhasil dimuat. Periksa koneksi internet/CDN.");
  map = L.map("fleetMap", { zoomControl: false, preferCanvas: true }).setView([-6.1905, 106.8175], 12);
  L.control.zoom({ position: "bottomright" }).addTo(map);
  L.tileLayer("https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
  }).addTo(map);

  GEOFENCES.forEach((stop) => {
    const circle = L.circle([stop.latitude, stop.longitude], {
      radius: stop.radius_m,
      color: "#e7ad55",
      weight: 1,
      opacity: 0.75,
      fillColor: "#e7ad55",
      fillOpacity: 0.10,
    }).addTo(map);
    circle.bindTooltip(`${stop.name} · ${stop.radius_m} m`, { direction: "top" });
    geofenceCircles.push(circle);

    const marker = L.marker([stop.latitude, stop.longitude], { icon: stopIcon }).addTo(map);
    marker.bindTooltip(stop.name, { direction: "top", offset: [0, -5] });
    stopMarkers.push(marker);
  });

  document.getElementById("mapLoading")?.classList.add("hidden");
  setTimeout(() => map.invalidateSize(), 100);
  return map;
}

export function updateVehicleMarkers(vehicles, selectedId, onVehicleClick) {
  if (!map) return;
  vehicles.forEach((vehicle) => {
    if (!vehicle.location) return;
    const { latitude, longitude } = vehicle.location;
    if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) return;
    const active = vehicle.status === "active";
    const html = `<div class="bus-marker ${vehicle.id === selectedId ? "selected" : ""} ${active ? "" : "offline"}"><i data-lucide="bus-front"></i></div>`;
    const icon = L.divIcon({ className: "bus-map-icon", html, iconSize: [30, 30], iconAnchor: [15, 15] });
    let marker = vehicleMarkers.get(vehicle.id);
    if (!marker) {
      marker = L.marker([latitude, longitude], { icon }).addTo(map);
      marker.on("click", () => onVehicleClick(vehicle.id));
      vehicleMarkers.set(vehicle.id, marker);
    } else {
      marker.setLatLng([latitude, longitude]);
      marker.setIcon(icon);
    }
    marker.bindPopup(`<strong>${vehicle.id}</strong><br>${latitude.toFixed(5)}, ${longitude.toFixed(5)}<br><span>${active ? "GPS aktif" : "Data lama / offline"}</span>`);
  });
}

export function drawHistory(locations) {
  if (!map) return;
  if (historyLine) map.removeLayer(historyLine);
  if (!Array.isArray(locations) || locations.length < 2) return;
  const points = locations
    .filter((p) => Number.isFinite(Number(p.latitude)) && Number.isFinite(Number(p.longitude)))
    .map((p) => [Number(p.latitude), Number(p.longitude)]);
  if (points.length < 2) return;
  historyLine = L.polyline(points, { color: "#73a8ff", weight: 3, opacity: .88, dashArray: "6 7" }).addTo(map);
}

export function focusVehicle(vehicleId) {
  const marker = vehicleMarkers.get(vehicleId);
  if (!map || !marker) return;
  map.flyTo(marker.getLatLng(), Math.max(map.getZoom(), 14), { duration: .65 });
  marker.openPopup();
}

export function fitFleet(vehicles) {
  if (!map) return;
  const points = vehicles.filter(v => v.location).map(v => [v.location.latitude, v.location.longitude]);
  if (points.length) map.fitBounds(L.latLngBounds(points).pad(.22), { maxZoom: 14 });
  else map.setView([-6.1905, 106.8175], 12);
}

export function getMap() { return map; }
