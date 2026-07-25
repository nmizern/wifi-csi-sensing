const els = {
  status: document.getElementById("status"),
  rate: document.getElementById("rate"),
  rssi: document.getElementById("rssi"),
  subs: document.getElementById("subs"),
  frames: document.getElementById("frames"),
};

const spectrum = document.getElementById("spectrum");
const waterfall = document.getElementById("waterfall");
let sctx = null;
let wctx = null;

let latest = null;
let frameCount = 0;
let stamps = [];
let scale = { min: 0, max: 40 };

// deep blue through green to red, amplitude low to high
const STOPS = [
  [12, 18, 60],
  [30, 90, 170],
  [20, 160, 160],
  [90, 200, 80],
  [230, 200, 60],
  [240, 100, 40],
];

function color(t) {
  t = Math.min(1, Math.max(0, t)) * (STOPS.length - 1);
  const i = Math.min(STOPS.length - 2, Math.floor(t));
  const f = t - i;
  const a = STOPS[i];
  const b = STOPS[i + 1];
  return `rgb(${a[0] + (b[0] - a[0]) * f | 0},${a[1] + (b[1] - a[1]) * f | 0},${a[2] + (b[2] - a[2]) * f | 0})`;
}

function fit(canvas, useDpr) {
  const dpr = useDpr ? window.devicePixelRatio || 1 : 1;
  const rect = canvas.getBoundingClientRect();
  canvas.width = Math.max(1, Math.round(rect.width * dpr));
  canvas.height = Math.max(1, Math.round(rect.height * dpr));
  const ctx = canvas.getContext("2d");
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  return ctx;
}

function resize() {
  sctx = fit(spectrum, true);
  wctx = fit(waterfall, false);
  wctx.fillStyle = "#0d1117";
  wctx.fillRect(0, 0, waterfall.width, waterfall.height);
}

function updateScale(amps) {
  let mn = Infinity;
  let mx = -Infinity;
  for (const a of amps) {
    if (a < mn) mn = a;
    if (a > mx) mx = a;
  }
  const pad = Math.max(1, (mx - mn) * 0.2);
  scale.min += (mn - pad - scale.min) * 0.05;
  scale.max += (mx + pad - scale.max) * 0.05;
}

function drawSpectrum() {
  if (!sctx) return;
  const w = spectrum.getBoundingClientRect().width;
  const h = spectrum.getBoundingClientRect().height;
  const pad = { l: 42, r: 8, t: 8, b: 20 };

  sctx.clearRect(0, 0, w, h);

  const span = Math.max(0.001, scale.max - scale.min);
  const y = (v) => pad.t + (h - pad.t - pad.b) * (1 - (v - scale.min) / span);

  sctx.strokeStyle = "#263040";
  sctx.fillStyle = "#7d8896";
  sctx.lineWidth = 1;
  sctx.font = "11px Consolas, monospace";
  sctx.textAlign = "right";

  for (let i = 0; i <= 4; i++) {
    const v = scale.min + (span * i) / 4;
    const py = Math.round(y(v)) + 0.5;
    sctx.beginPath();
    sctx.moveTo(pad.l, py);
    sctx.lineTo(w - pad.r, py);
    sctx.stroke();
    sctx.fillText(v.toFixed(1), pad.l - 8, py + 4);
  }

  if (!latest || !latest.amps.length) return;
  const amps = latest.amps;
  const step = (w - pad.l - pad.r) / Math.max(1, amps.length - 1);
  const x = (i) => pad.l + i * step;

  sctx.beginPath();
  sctx.moveTo(x(0), y(amps[0]));
  for (let i = 1; i < amps.length; i++) sctx.lineTo(x(i), y(amps[i]));

  const fill = sctx.createLinearGradient(0, pad.t, 0, h - pad.b);
  fill.addColorStop(0, "rgba(63,185,80,0.28)");
  fill.addColorStop(1, "rgba(63,185,80,0)");
  sctx.lineTo(x(amps.length - 1), h - pad.b);
  sctx.lineTo(x(0), h - pad.b);
  sctx.closePath();
  sctx.fillStyle = fill;
  sctx.fill();

  sctx.beginPath();
  sctx.moveTo(x(0), y(amps[0]));
  for (let i = 1; i < amps.length; i++) sctx.lineTo(x(i), y(amps[i]));
  sctx.strokeStyle = "#3fb950";
  sctx.lineWidth = 1.6;
  sctx.stroke();

  sctx.fillStyle = "#7d8896";
  sctx.textAlign = "center";
  sctx.fillText("0", pad.l, h - 6);
  sctx.fillText(String(amps.length - 1), w - pad.r, h - 6);
}

function pushWaterfall(amps) {
  if (!wctx || !amps.length) return;
  const w = waterfall.width;
  const h = waterfall.height;

  wctx.drawImage(waterfall, -1, 0);

  const span = Math.max(0.001, scale.max - scale.min);
  const cell = h / amps.length;
  for (let i = 0; i < amps.length; i++) {
    wctx.fillStyle = color((amps[i] - scale.min) / span);
    wctx.fillRect(w - 1, h - (i + 1) * cell, 1, Math.ceil(cell));
  }
}

function onFrame(msg) {
  latest = msg;
  frameCount++;

  const now = performance.now();
  stamps.push(now);
  while (stamps.length && now - stamps[0] > 2000) stamps.shift();

  updateScale(msg.amps);
  pushWaterfall(msg.amps);

  els.frames.textContent = frameCount;
  els.rssi.textContent = `${msg.rssi} dBm`;
  els.subs.textContent = msg.amps.length;
  els.rate.textContent = `${(stamps.length / 2).toFixed(1)}/s`;
}

function setStatus(text, online) {
  els.status.textContent = text;
  els.status.className = `value ${online ? "on" : "off"}`;
}

function connect(path) {
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  const ws = new WebSocket(`${proto}//${location.host}${path}`);

  ws.onopen = () => setStatus("live", true);
  ws.onmessage = (e) => onFrame(JSON.parse(e.data));
  ws.onclose = () => {
    setStatus("reconnecting", false);
    setTimeout(() => connect(path), 1000);
  };
  ws.onerror = () => ws.close();
}

function loop() {
  drawSpectrum();
  requestAnimationFrame(loop);
}

window.addEventListener("resize", resize);
resize();
loop();

fetch("/api/info")
  .then((r) => r.json())
  .then((info) => connect(info.websocket))
  .catch(() => connect("/ws/csi"));
