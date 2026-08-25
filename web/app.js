const page = document.body.dataset.page;
const notice = document.querySelector("#notice");

function text(value, fallback = "-") {
  if (value === undefined || value === null || value === "") return fallback;
  return String(value);
}

function time(value) {
  if (!value) return "-";
  return new Date(value).toLocaleString();
}

function setNotice(message, failed = false) {
  if (!notice) return;
  notice.textContent = message;
  notice.classList.add("visible");
  notice.style.borderColor = failed ? "#a33131" : "#1f596f";
}

async function request(path, options = {}) {
  const response = await fetch(path, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  const payload = await response.json();
  if (!response.ok) throw new Error(payload.error || `Request failed (${response.status})`);
  return payload;
}

function updateSummary(ring, count, label) {
  document.querySelector("#ring-number").textContent = text(ring?.number, "No ring");
  document.querySelector("#ring-phase").textContent = text(ring?.phase, "idle");
  document.querySelector("#ring-stroke").textContent = text(ring?.stroke, "0");
  document.querySelector("#item-count").textContent = text(count, "0");
  document.querySelector("#item-label").textContent = label;
}

async function loadOperations() {
  const payload = await request("/api/operations");
  updateSummary(payload.ring, payload.items.length, "Operations");
  const rows = payload.items.map((item) => `<tr><td>${text(item.kind)}</td><td>${text(item.status)}</td><td class="wrap">${text(item.summary)}</td><td>${text(item.generation)}</td><td>${time(item.updated_at)}</td></tr>`).join("");
  document.querySelector("tbody").innerHTML = rows || `<tr><td colspan="5" class="muted">No operations recorded</td></tr>`;
}

async function postOperation(action, number = 0, value = 0) {
  const buttons = [...document.querySelectorAll("button[data-action]")];
  buttons.forEach((button) => { button.disabled = true; });
  try {
    await request("/api/operations", { method: "POST", body: JSON.stringify({ action, number, value }) });
    setNotice(`${action} accepted`);
    await loadOperations();
  } catch (error) {
    setNotice(error.message, true);
  } finally {
    buttons.forEach((button) => { button.disabled = false; });
  }
}

async function loadEquipment() {
  const payload = await request("/api/equipment");
  const healthy = payload.items.filter((item) => item.healthy).length;
  updateSummary(payload.ring, payload.items.length, "Equipment");
  document.querySelector("#healthy-count").textContent = `${healthy}/${payload.items.length}`;
  const rows = payload.items.map((item) => `<tr><td>${text(item.name)}</td><td>${text(item.mode)}</td><td class="state ${item.healthy ? "ok" : "bad"}">${item.healthy ? "Healthy" : "Attention"}</td><td>${item.running ? "Running" : "Stopped"}</td><td class="wrap">${text(item.message)}</td><td>${time(item.updated_at)}</td></tr>`).join("");
  document.querySelector("tbody").innerHTML = rows;
}

async function loadInterlocks() {
  const payload = await request("/api/interlocks");
  const granted = payload.permits.filter((item) => item.granted).length;
  updateSummary(payload.ring, payload.permits.length, "Permits");
  document.querySelector("#granted-count").textContent = `${granted}/${payload.permits.length}`;
  const rows = payload.permits.map((item) => `<tr><td>${text(item.kind)}</td><td class="state ${item.granted ? "ok" : "bad"}">${item.granted ? "Granted" : "Blocked"}</td><td class="wrap">${text(item.reasons?.join(", "), "No blocking reason")}</td><td class="wrap">${text(item.evidence?.join(", "))}</td><td>${time(item.created_at)}</td></tr>`).join("");
  document.querySelector("tbody").innerHTML = rows || `<tr><td colspan="5" class="muted">No permit evaluations</td></tr>`;
}

async function loadIncidents() {
  const payload = await request("/api/incidents");
  const unresolved = payload.items.filter((item) => !item.resolved).length;
  const ring = (await request("/api/dashboard")).ring;
  updateSummary(ring, payload.items.length, "Incidents");
  document.querySelector("#open-count").textContent = text(unresolved, "0");
  const rows = payload.items.map((item) => `<tr><td>${text(item.component)}</td><td>${text(item.severity)}</td><td class="wrap">${text(item.message)}</td><td class="state ${item.resolved ? "ok" : "bad"}">${item.resolved ? "Resolved" : "Open"}</td><td>${time(item.occurred_at)}</td><td>${item.resolved ? "" : `<button data-resolve="${item.id}">Resolve</button>`}</td></tr>`).join("");
  document.querySelector("tbody").innerHTML = rows || `<tr><td colspan="6" class="muted">No incidents recorded</td></tr>`;
  document.querySelectorAll("button[data-resolve]").forEach((button) => button.addEventListener("click", async () => {
    await request(`/api/incidents/${button.dataset.resolve}/resolve`, { method: "POST" });
    await loadIncidents();
  }));
}

document.querySelectorAll("button[data-action]").forEach((button) => button.addEventListener("click", () => {
  const number = Number(document.querySelector("#ring-input")?.value || 0);
  const value = Number(button.dataset.value || 0);
  postOperation(button.dataset.action, number, value);
}));

document.querySelector("#incident-form")?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = new FormData(event.currentTarget);
  try {
    await request("/api/incidents", { method: "POST", body: JSON.stringify(Object.fromEntries(form.entries())) });
    event.currentTarget.reset();
    await loadIncidents();
  } catch (error) {
    setNotice(error.message, true);
  }
});

const loaders = { operations: loadOperations, equipment: loadEquipment, interlocks: loadInterlocks, incidents: loadIncidents };
loaders[page]?.().catch((error) => setNotice(error.message, true));
