import { wash } from "./shader.js";
const compact = matchMedia("(max-width:950px)").matches;
const tint = compact ? () => {} : wash(document.querySelector("#wash"));
// A displaced line field. Redraw only on visible scroll or resize.
const canvas = document.querySelector("#terrain"),
  ctx = canvas.getContext("2d");
const reduced = matchMedia("(prefers-reduced-motion: reduce)");
let queued = false;
function paint() {
  queued = false;
  const { width: w, height: h, bottom } = canvas.getBoundingClientRect();
  if (bottom < 0) return;
  const d = Math.min(devicePixelRatio, compact ? 1 : 2);
  if (
    canvas.width !== Math.round(w * d) ||
    canvas.height !== Math.round(h * d)
  ) {
    canvas.width = Math.round(w * d);
    canvas.height = Math.round(h * d);
  }
  ctx.setTransform(d, 0, 0, d, 0, 0);
  ctx.clearRect(0, 0, w, h);
  const phase = reduced.matches ? 0 : (scrollY / h) * 2;
  tint(phase);
  ctx.lineWidth = 0.85;
  for (let n = 0; n < (compact ? 42 : 115); n++) {
    const t = n / (compact ? 41 : 114);
    ctx.strokeStyle = "rgba(0,96,70," + (0.48 - 0.26 * t) + ")";
    ctx.beginPath();
    for (let x = 0; x <= w + 4; x += 4) {
      const u = x / w;
      const hill = Math.exp(-((u - 0.92 + 0.14 * t) ** 2) / 0.075);
      const y =
        0.89 +
        0.35 * t -
        (w < 950 ? 0.28 : 0.65) * hill * (1 - 0.5 * t) +
        0.06 * Math.sin(10 * u + 4 * t + phase) +
        0.028 * Math.cos(17 * u - 6 * t + phase);
      ctx.lineTo(x, h * y);
    }
    ctx.stroke();
  }
}
function schedule() {
  if (!queued) {
    queued = true;
    requestAnimationFrame(paint);
  }
}
addEventListener("resize", schedule);
addEventListener(
  "scroll",
  () => {
    if (!reduced.matches) schedule();
  },
  { passive: true },
);
reduced.addEventListener("change", schedule);
paint();
