import { API_BASE } from "./config.js";

async function request(path) {
  const response = await fetch(`${API_BASE}${path}`, {
    method: "GET",
    headers: { Accept: "application/json" },
    cache: "no-store",
  });

  const raw = await response.text();
  let payload = null;
  try { payload = raw ? JSON.parse(raw) : null; } catch { payload = raw; }

  if (!response.ok) {
    const message = payload?.error || `HTTP ${response.status}`;
    throw new Error(message);
  }
  return payload;
}

export const FleetAPI = {
  health() {
    return request("/health");
  },
  latestLocation(vehicleId) {
    return request(`/vehicles/${encodeURIComponent(vehicleId)}/location`);
  },
  locationHistory(vehicleId, start, end) {
    const params = new URLSearchParams({ start: String(start), end: String(end) });
    return request(`/vehicles/${encodeURIComponent(vehicleId)}/history?${params.toString()}`);
  },
};
