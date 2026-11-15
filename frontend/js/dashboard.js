import { FleetAPI } from "./api.js";
import { VEHICLES, GEOFENCES, POLL_INTERVAL_MS, ACTIVE_WINDOW_SECONDS } from "./config.js";
import { initMap, updateVehicleMarkers, drawHistory, focusVehicle, fitFleet } from "./map.js";

const state = {
  vehicles: VEHICLES.map((v) => ({ ...v, location: null, status: "offline", error: null })),
  selectedId: VEHICLES[0].id,
  history: [],
  chart: null,
  polling: false,
  lastHistoryStart: null,
  lastHistoryEnd: null,
};

const $ = (id) => document.getElementById(id);
const numberFormat = new Intl.NumberFormat("id-ID");

function escapeHtml(value) {
  return String(value ?? "").replace(/[&<>"']/g, (char) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[char]));
}

function formatDate(timestamp, withSeconds = true) {
  if (!timestamp) return "—";
  const date = new Date(Number(timestamp) * 1000);
  if (Number.isNaN(date.getTime())) return "—";
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit", month: "short", year: "numeric",
    hour: "2-digit", minute: "2-digit", ...(withSeconds ? { second: "2-digit" } : {}),
    hour12: false,
  }).format(date);
}

function timeAgo(timestamp) {
  if (!timestamp) return "Belum ada data";
  const seconds = Math.max(0, Math.floor(Date.now() / 1000 - Number(timestamp)));
  if (seconds < 2) return "Baru saja";
  if (seconds < 60) return `${seconds} detik lalu`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} menit lalu`;
  return `${Math.floor(minutes / 60)} jam lalu`;
}

function haversineMeters(aLat, aLng, bLat, bLng) {
  const toRad = (value) => value * Math.PI / 180;
  const earthRadius = 6371000;
  const dLat = toRad(bLat - aLat);
  const dLng = toRad(bLng - aLng);
  const a = Math.sin(dLat / 2) ** 2 + Math.cos(toRad(aLat)) * Math.cos(toRad(bLat)) * Math.sin(dLng / 2) ** 2;
  return 2 * earthRadius * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

function nearestStop(location) {
  if (!location) return null;
  return GEOFENCES.map((stop) => ({
    ...stop,
    distance: haversineMeters(location.latitude, location.longitude, stop.latitude, stop.longitude),
  })).sort((a, b) => a.distance - b.distance)[0];
}

function isActive(vehicle) {
  if (!vehicle.location?.timestamp) return false;
  const age = Date.now() / 1000 - Number(vehicle.location.timestamp);
  return age >= -10 && age <= ACTIVE_WINDOW_SECONDS;
}

function updateVehicleStatuses() {
  state.vehicles.forEach((vehicle) => { vehicle.status = isActive(vehicle) ? "active" : "offline"; });
}

function renderMetrics() {
  const active = state.vehicles.filter(v => v.status === "active").length;
  const inside = state.vehicles.filter((v) => {
    if (v.status !== "active") return false;
    const stop = nearestStop(v.location);
    return stop && stop.distance <= stop.radius_m;
  }).length;
  $("metricTotal").textContent = String(state.vehicles.length).padStart(2, "0");
  $("metricActive").textContent = numberFormat.format(active);
  $("metricGeofence").textContent = numberFormat.format(inside);
  $("metricRecords").textContent = state.history.length ? numberFormat.format(state.history.length) : "—";
  $("activeFoot").textContent = active === 0 ? "Belum ada GPS aktif" : `${active} dari ${state.vehicles.length} kendaraan`;
  $("navVehicleCount").textContent = String(state.vehicles.length).padStart(2, "0");
  $("vehicleCountBadge").textContent = String(state.vehicles.length).padStart(2, "0");
}

function renderVehicleList() {
  const query = $("vehicleSearch").value.trim().toLowerCase();
  const filtered = state.vehicles.filter(v => v.id.toLowerCase().includes(query) || v.label.toLowerCase().includes(query));
  if (!filtered.length) {
    $("vehicleList").innerHTML = '<div class="empty-state compact">Kendaraan tidak ditemukan.</div>';
    return;
  }
  $("vehicleList").innerHTML = filtered.map((vehicle) => {
    const loc = vehicle.location;
    const active = vehicle.status === "active";
    const subtitle = loc ? `${Number(loc.latitude).toFixed(4)}, ${Number(loc.longitude).toFixed(4)}` : (vehicle.error ? "Belum ada lokasi dari API" : "Menunggu GPS pertama");
    return `<button class="vehicle-item ${vehicle.id === state.selectedId ? "selected" : ""}" data-vehicle-id="${escapeHtml(vehicle.id)}" type="button">
      <span class="vehicle-symbol"><i data-lucide="bus-front"></i></span>
      <span class="vehicle-info"><strong>${escapeHtml(vehicle.id)}</strong><small>${escapeHtml(subtitle)}</small></span>
      <span class="vehicle-meta"><span class="vehicle-status"><i class="status-dot ${active ? "online" : "gray-dot"}"></i>${active ? "Active" : "Offline"}</span><small class="vehicle-time">${loc ? escapeHtml(timeAgo(loc.timestamp)) : "No signal"}</small></span>
    </button>`;
  }).join("");
  document.querySelectorAll("[data-vehicle-id]").forEach((button) => {
    button.addEventListener("click", () => selectVehicle(button.dataset.vehicleId, true));
  });
  window.lucide?.createIcons();
}

function renderSelectedVehicle() {
  const vehicle = state.vehicles.find(v => v.id === state.selectedId);
  if (!vehicle) return;
  const loc = vehicle.location;
  const nearest = nearestStop(loc);
  $("selectedVehicleChip").textContent = vehicle.id;
  $("detailVehicleId").textContent = vehicle.id;
  $("detailStatus").innerHTML = `<i class="status-dot ${vehicle.status === "active" ? "online" : "gray-dot"}"></i>${vehicle.status === "active" ? "GPS aktif" : "Menunggu / offline"}`;
  $("detailTimestamp").textContent = loc ? formatDate(loc.timestamp) : "—";
  $("detailAge").textContent = loc ? timeAgo(loc.timestamp) : "Belum ada data lokasi";
  $("detailLat").textContent = loc ? Number(loc.latitude).toFixed(6) : "—";
  $("detailLng").textContent = loc ? Number(loc.longitude).toFixed(6) : "—";
  $("detailNearestStop").textContent = nearest ? `${nearest.name.replace("Halte ", "")} · ${(nearest.distance / 1000).toFixed(2)} km` : "—";
}

function renderGeofences() {
  const rows = GEOFENCES.map((stop) => {
    const closest = state.vehicles.map((vehicle) => ({ vehicle, distance: vehicle.location ? haversineMeters(vehicle.location.latitude, vehicle.location.longitude, stop.latitude, stop.longitude) : Infinity })).sort((a, b) => a.distance - b.distance)[0];
    const inZone = closest && closest.distance <= stop.radius_m;
    const distanceText = Number.isFinite(closest?.distance) ? `${Math.round(closest.distance)} m` : "No GPS";
    const statusText = inZone ? `Dalam radius · ${closest.vehicle.id}` : (Number.isFinite(closest?.distance) ? `Terdekat · ${closest.vehicle.id}` : "Menunggu GPS");
    return `<div class="geofence-item"><div class="geofence-stop"><span class="stop-marker"><i data-lucide="map-pin"></i></span><span><strong>${escapeHtml(stop.name)}</strong><small>${escapeHtml(statusText)}</small></span></div><div class="geofence-distance"><strong class="${inZone ? "inside" : ""}">${distanceText}</strong><small>Radius ${stop.radius_m} m</small></div></div>`;
  }).join("");
  $("geofenceList").innerHTML = rows;
  window.lucide?.createIcons();
}

function renderChart(locations) {
  const canvas = $("locationChart");
  const empty = $("chartEmpty");
  if (!Array.isArray(locations) || locations.length === 0) {
    if (state.chart) { state.chart.destroy(); state.chart = null; }
    empty.style.display = "flex";
    return;
  }
  empty.style.display = "none";
  if (!window.Chart) return;
  const labels = locations.map((item) => new Date(Number(item.timestamp) * 1000).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", second: "2-digit", hour12: false }));
  const data = {
    labels,
    datasets: [
      { label: "Latitude", data: locations.map(item => Number(item.latitude)), borderColor: "#5b9aff", backgroundColor: "rgba(91,154,255,.08)", borderWidth: 2, pointRadius: 0, pointHoverRadius: 3, tension: .28 },
      { label: "Longitude", data: locations.map(item => Number(item.longitude)), borderColor: "#b18aff", backgroundColor: "rgba(177,138,255,.08)", borderWidth: 2, pointRadius: 0, pointHoverRadius: 3, tension: .28 },
    ],
  };
  if (state.chart) {
    state.chart.data = data;
    state.chart.update("none");
  } else {
    state.chart = new Chart(canvas, {
      type: "line",
      data,
      options: {
        responsive: true, maintainAspectRatio: false, animation: false,
        interaction: { mode: "index", intersect: false },
        plugins: { legend: { display: false }, tooltip: { backgroundColor: "#0a1525", borderColor: "rgba(148,163,184,.2)", borderWidth: 1, titleColor: "#e6eef9", bodyColor: "#aabbd0", padding: 9 } },
        scales: {
          x: { grid: { display: false }, ticks: { color: "#647b98", maxTicksLimit: 6, font: { size: 8 } }, border: { display: false } },
          y: { grid: { color: "rgba(148,163,184,.08)" }, ticks: { color: "#647b98", maxTicksLimit: 4, font: { size: 8 } }, border: { display: false } },
        },
      },
    });
  }
}

async function loadHistory(vehicleId, start, end, { updateTable = false } = {}) {
  try {
    const locations = await FleetAPI.locationHistory(vehicleId, start, end);
    state.history = Array.isArray(locations) ? locations : [];
    state.lastHistoryStart = start;
    state.lastHistoryEnd = end;
    if (vehicleId === state.selectedId) {
      renderChart(state.history.slice(-120));
      drawHistory(state.history);
    }
    if (updateTable) renderHistoryTable(state.history);
    renderMetrics();
    return state.history;
  } catch (error) {
    if (updateTable) {
      $("historyResultText").textContent = `Gagal mengambil riwayat: ${error.message}`;
      $("historyTableBody").innerHTML = `<tr><td colspan="5" class="table-empty">${escapeHtml(error.message)}</td></tr>`;
    }
    throw error;
  }
}

function renderHistoryTable(locations) {
  const rows = [...locations].reverse().slice(0, 100);
  $("historyResultText").textContent = `${numberFormat.format(locations.length)} record ditemukan · menampilkan ${numberFormat.format(rows.length)} data terbaru`;
  $("historyTableBody").innerHTML = rows.length ? rows.map((item, index) => `<tr><td>${String(index + 1).padStart(2, "0")}</td><td>${escapeHtml(formatDate(item.timestamp))}</td><td>${Number(item.latitude).toFixed(6)}</td><td>${Number(item.longitude).toFixed(6)}</td><td>${escapeHtml(item.vehicle_id || $("historyVehicle").value)}</td></tr>`).join("") : '<tr><td colspan="5" class="table-empty">Tidak ada data pada rentang waktu tersebut.</td></tr>';
  $("exportHistoryButton").disabled = locations.length === 0;
}

function exportHistoryCsv() {
  if (!state.history.length) return;
  const header = ["vehicle_id", "timestamp", "latitude", "longitude"];
  const rows = state.history.map(item => [item.vehicle_id, item.timestamp, item.latitude, item.longitude]);
  const csv = [header, ...rows].map(row => row.map(value => `"${String(value ?? "").replace(/"/g, '""')}"`).join(",")).join("\r\n");
  const blob = new Blob(["\ufeff", csv], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `fleet-history-${$("historyVehicle").value}-${Date.now()}.csv`;
  link.click();
  URL.revokeObjectURL(url);
}

async function refreshLocations() {
  if (state.polling) return;
  state.polling = true;
  try {
    const results = await Promise.allSettled(state.vehicles.map(vehicle => FleetAPI.latestLocation(vehicle.id)));
    results.forEach((result, index) => {
      const vehicle = state.vehicles[index];
      if (result.status === "fulfilled") {
        const data = result.value;
        if (data && Number.isFinite(Number(data.latitude)) && Number.isFinite(Number(data.longitude))) {
          vehicle.location = data;
          vehicle.error = null;
        }
      } else {
        vehicle.error = result.reason?.message || "API error";
      }
    });
    updateVehicleStatuses();
    renderMetrics();
    renderVehicleList();
    renderSelectedVehicle();
    renderGeofences();
    updateVehicleMarkers(state.vehicles, state.selectedId, (id) => selectVehicle(id, true));
    window.lucide?.createIcons();
    const latest = Math.max(0, ...state.vehicles.map(v => Number(v.location?.timestamp || 0)));
    $("lastSync").textContent = latest ? `GPS terakhir ${timeAgo(latest)}` : "Belum ada data GPS";
    $("mapUpdated").textContent = latest ? `GPS sync ${new Date(latest * 1000).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit", second: "2-digit", hour12: false })}` : "GPS sync —";
  } finally {
    state.polling = false;
  }
}

async function checkHealth() {
  const dotIds = ["sidebarApiDot", "topApiDot"];
  try {
    await FleetAPI.health();
    dotIds.forEach(id => $(id).className = "status-dot online");
    $("sidebarApiStatus").textContent = "Connected · Healthy";
    $("topApiStatus").textContent = "API connected";
  } catch (error) {
    dotIds.forEach(id => $(id).className = "status-dot offline");
    $("sidebarApiStatus").textContent = "Backend unavailable";
    $("topApiStatus").textContent = "API disconnected";
  }
}

async function selectVehicle(vehicleId, moveMap = false) {
  if (!state.vehicles.some(v => v.id === vehicleId)) return;
  state.selectedId = vehicleId;
  $("historyVehicle").value = vehicleId;
  renderVehicleList();
  renderSelectedVehicle();
  if (moveMap) focusVehicle(vehicleId);
  const end = Math.floor(Date.now() / 1000);
  const start = end - 15 * 60;
  try {
    await loadHistory(vehicleId, start, end);
  } catch (error) {
    console.warn("Location history unavailable:", error.message);
    state.history = [];
    renderChart([]);
  }
}

function setDefaultHistoryRange() {
  const now = new Date();
  const earlier = new Date(now.getTime() - 60 * 60 * 1000);
  const toLocalInput = (date) => {
    const offset = date.getTimezoneOffset() * 60000;
    return new Date(date.getTime() - offset).toISOString().slice(0, 16);
  };
  $("historyStart").value = toLocalInput(earlier);
  $("historyEnd").value = toLocalInput(now);
}

function updateClock() {
  const now = new Date();
  const formatted = new Intl.DateTimeFormat("id-ID", { weekday: "long", day: "2-digit", month: "long", year: "numeric" }).format(now);
  const clock = new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", second: "2-digit", hour12: false }).format(now);
  $("currentDate").textContent = formatted;
  $("footerClock").textContent = clock;
}

function bindEvents() {
  $("vehicleSearch").addEventListener("input", renderVehicleList);
  $("refreshButton").addEventListener("click", async () => {
    $("refreshButton").classList.add("spinning");
    await Promise.all([checkHealth(), refreshLocations()]);
    $("refreshButton").classList.remove("spinning");
  });
  $("fitMapButton").addEventListener("click", () => fitFleet(state.vehicles));
  $("historyForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const vehicleId = $("historyVehicle").value;
    const startDate = new Date($("historyStart").value);
    const endDate = new Date($("historyEnd").value);
    if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime()) || startDate > endDate) {
      $("historyResultText").textContent = "Rentang waktu tidak valid. Pastikan Start time sebelum End time.";
      return;
    }
    const start = Math.floor(startDate.getTime() / 1000);
    const end = Math.floor(endDate.getTime() / 1000);
    const button = $("historySubmit");
    button.disabled = true;
    button.innerHTML = '<span class="spinner"></span> Loading';
    try {
      state.selectedId = vehicleId;
      renderVehicleList();
      renderSelectedVehicle();
      await loadHistory(vehicleId, start, end, { updateTable: true });
      focusVehicle(vehicleId);
    } catch (error) {
      console.error(error);
    } finally {
      button.disabled = false;
      button.innerHTML = '<i data-lucide="search"></i> Load history';
      window.lucide?.createIcons();
    }
  });
  $("historyVehicle").addEventListener("change", (event) => selectVehicle(event.target.value, false));
  $("exportHistoryButton").addEventListener("click", exportHistoryCsv);
}

async function start() {
  try {
    initMap((id) => selectVehicle(id, true));
  } catch (error) {
    console.error(error);
    $("mapLoading").innerHTML = `<span>${escapeHtml(error.message)}</span>`;
  }
  $("historyVehicle").innerHTML = VEHICLES.map(v => `<option value="${escapeHtml(v.id)}">${escapeHtml(v.id)}</option>`).join("");
  setDefaultHistoryRange();
  updateClock();
  bindEvents();
  window.lucide?.createIcons();

  await Promise.all([checkHealth(), refreshLocations()]);
  await selectVehicle(state.selectedId, false);
  setInterval(() => { checkHealth(); refreshLocations(); }, POLL_INTERVAL_MS);
  setInterval(updateClock, 1000);
}

start();
