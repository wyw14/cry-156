const api = async (path, options = {}) => {
  const response = await fetch(path, { headers: { "Content-Type": "application/json", ...(options.headers || {}) }, ...options });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || `HTTP ${response.status}`);
  return body;
};

const escapeHTML = value => String(value ?? "").replace(/[&<>'"]/g, char => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" }[char]));
const timeText = value => value ? new Date(value).toLocaleString() : "-";
const statusClass = value => ["available", "released", "ok", "clear"].includes(value) ? "good" : ["failed", "faulted", "stopped", "revoked", "critical"].includes(value) ? "bad" : "warn";
const badge = value => `<span class="status ${statusClass(value)}">${escapeHTML(value || "unknown")}</span>`;
const setUpdated = () => { const node = document.querySelector("#updated"); if (node) node.textContent = `Updated ${new Date().toLocaleTimeString()}`; };
const setConnection = online => { const dot = document.querySelector(".dot"); if (dot) dot.classList.toggle("offline", !online); };
const empty = (columns, text) => `<tr><td colspan="${columns}" class="empty">${escapeHTML(text)}</td></tr>`;

async function loadBays() {
  const [bays, operations] = await Promise.all([api("/api/bays"), api("/api/operations")]);
  document.querySelector("#bayRows").innerHTML = bays.length ? bays.map(item => `<tr><td><strong>${escapeHTML(item.id)}</strong></td><td>${escapeHTML(item.size_class)}</td><td>${badge(item.status)}</td><td>${escapeHTML(item.operation_id || "-")}</td><td>${item.revision}</td><td>${timeText(item.updated_at)}</td></tr>`).join("") : empty(6, "No deicing bays configured");
  document.querySelector("#operationRows").innerHTML = operations.length ? operations.map(item => `<tr><td>${escapeHTML(item.aircraft.registration)}</td><td>${escapeHTML(item.aircraft.flight)}</td><td>${escapeHTML(item.bay_id)}</td><td>${badge(item.state)}</td><td>${timeText(item.updated_at)}</td></tr>`).join("") : empty(5, "No active operations");
  document.querySelector("#availableCount").textContent = bays.filter(item => item.status === "available").length;
  document.querySelector("#occupiedCount").textContent = bays.filter(item => item.status !== "available").length;
  document.querySelector("#activeCount").textContent = operations.filter(item => !["released", "stopped"].includes(item.state)).length;
  document.querySelector("#releasedCount").textContent = operations.filter(item => item.state === "released").length;
}

async function loadSpray() {
  const [operations, trucks] = await Promise.all([api("/api/operations"), api("/api/trucks")]);
  document.querySelector("#sprayRows").innerHTML = operations.length ? operations.map(item => `<tr><td>${escapeHTML(item.aircraft.registration)}</td><td>${escapeHTML(item.bay_id)}</td><td>${badge(item.state)}</td><td>${Object.keys(item.plan.commands || {}).length}</td><td>${escapeHTML(item.plan.revision || "-")}</td><td><button class="btn danger" data-stop="${escapeHTML(item.id)}">Stop</button></td></tr>`).join("") : empty(6, "No spray operations");
  document.querySelector("#truckRows").innerHTML = trucks.map(item => `<tr><td><strong>${escapeHTML(item.id)}</strong></td><td>${badge(item.status)}</td><td>${escapeHTML(item.operation_id || "-")}</td><td>${item.nozzles.length}</td><td>${item.tank_liters}</td><td>${timeText(item.updated_at)}</td></tr>`).join("");
  document.querySelectorAll("[data-stop]").forEach(button => button.addEventListener("click", async () => {
    await api(`/api/operations/${button.dataset.stop}/emergency`, { method: "POST", body: JSON.stringify({ reason: "operator emergency stop" }) });
    await loadSpray();
  }));
}

async function loadHoldover() {
  const [windows, permits] = await Promise.all([api("/api/holdover"), api("/api/permits")]);
  const now = Date.now();
  document.querySelector("#holdoverRows").innerHTML = windows.length ? windows.map(item => `<tr><td>${escapeHTML(item.operation_id)}</td><td>${badge(item.paused ? "paused" : "active")}</td><td>${timeText(item.starts_at)}</td><td>${timeText(item.expires_at)}</td><td>${Math.max(0, Math.floor((new Date(item.expires_at).getTime() - now) / 60000))} min</td><td>${escapeHTML(item.reason || "-")}</td></tr>`).join("") : empty(6, "No active holdover windows");
  document.querySelector("#permitRows").innerHTML = permits.length ? permits.map(item => `<tr><td>${escapeHTML(item.id)}</td><td>${escapeHTML(item.operation_id)}</td><td>${badge(item.revoked ? "revoked" : "valid")}</td><td>${timeText(item.issued_at)}</td><td>${timeText(item.expires_at)}</td></tr>`).join("") : empty(5, "No release permits issued");
  document.querySelector("#windowCount").textContent = windows.length;
  document.querySelector("#permitCount").textContent = permits.filter(item => !item.revoked).length;
  document.querySelector("#pausedCount").textContent = windows.filter(item => item.paused).length;
  document.querySelector("#expiringCount").textContent = windows.filter(item => new Date(item.expires_at).getTime() - now < 10 * 60000).length;
}

async function loadIncidents() {
  const [incidents, runoff] = await Promise.all([api("/api/incidents"), api("/api/runoff")]);
  document.querySelector("#incidentRows").innerHTML = incidents.length ? incidents.map(item => `<tr><td>${timeText(item.occurred_at)}</td><td>${badge(item.severity)}</td><td>${escapeHTML(item.operation_id || "-")}</td><td>${escapeHTML(item.message)}</td></tr>`).join("") : empty(4, "No operational incidents");
  document.querySelector("#runoffRows").innerHTML = runoff.length ? runoff.map(item => `<tr><td>${escapeHTML(item.id)}</td><td>${escapeHTML(item.operation_id)}</td><td>${escapeHTML(item.bay_id)}</td><td>${item.liters}</td><td>${timeText(item.closed_at)}</td></tr>`).join("") : empty(5, "No runoff closure records");
  document.querySelector("#incidentCount").textContent = incidents.length;
  document.querySelector("#criticalCount").textContent = incidents.filter(item => item.severity === "critical").length;
  document.querySelector("#runoffTotal").textContent = runoff.reduce((sum, item) => sum + item.liters, 0);
  document.querySelector("#closureCount").textContent = runoff.length;
}

async function createOperation(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const notice = document.querySelector("#createNotice");
  try {
    const payload = { aircraft: { registration: form.registration.value, flight: form.flight.value, type_code: form.type_code.value }, station_id: form.station_id.value };
    const created = await api("/api/operations", { method: "POST", body: JSON.stringify(payload) });
    notice.className = "notice";
    notice.textContent = `Operation ${created.id} started in bay ${created.bay_id}`;
    form.reset();
    await loadSpray();
  } catch (error) {
    notice.className = "notice error";
    notice.textContent = error.message;
  }
}

async function refresh() {
  try {
    const view = document.body.dataset.view;
    if (view === "bays") await loadBays();
    if (view === "spray") await loadSpray();
    if (view === "holdover") await loadHoldover();
    if (view === "incidents") await loadIncidents();
    setConnection(true);
    setUpdated();
  } catch (error) {
    setConnection(false);
    const notice = document.querySelector("#pageNotice");
    if (notice) { notice.className = "notice error"; notice.textContent = error.message; }
  }
}

document.querySelector("#operationForm")?.addEventListener("submit", createOperation);
document.querySelector("#refresh")?.addEventListener("click", refresh);
refresh();
setInterval(refresh, 15000);
