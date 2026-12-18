if (matchMedia("(min-width: 951px)").matches) {
  if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
    window.addEventListener("load", async () => {
      for (const name of ["gsap", "trigger", "lenis", "story"]) {
        const ok = await new Promise((resolve) => {
          const s = document.createElement("script");
          s.src = name + ".js";
          s.onload = () => resolve(true);
          s.onerror = () => resolve(false);
          document.head.append(s);
        });
        if (!ok) break;
      }
    });
  }
}
import "./terrain.js";
import { estimate, money, csv } from "./domain.js";
const $ = (id) => document.getElementById(id),
  dialog = document.querySelector("dialog"),
  scenario = $("scenario");
const local = document.querySelector('meta[name="service"]') !== null;
const url = new URL(location.href);
scenario.value = ["partial", "unknown"].includes(
  url.searchParams.get("scenario"),
)
  ? url.searchParams.get("scenario")
  : "full";
let excluded = [],
  result,
  selected,
  busy = false,
  revision = 0;
function draw() {
  result = estimate(scenario.value, excluded);
  $("items").innerHTML = result.rows
    .filter((v) => v.cents !== null)
    .map(
      (v) =>
        `<button class="item" data-id="${v.id}"><span class="line"><span>${v.name} ↗</span><span>${v.excluded ? "Excluded" : money(v.cents)}</span></span><small>${v.gb} GB × $0.08 / GB-month</small><div class="bar" style="--w:${v.excluded ? 0 : v.gb}%"></div></button>`,
    )
    .join("");
  $("amount").textContent = money(result.total);
  $("count").textContent =
    (result.partial ? "Partial · " : "") + result.count + " included";
  $("subtotal").textContent =
    money(result.total) + " / month" + (result.partial ? " · partial" : "");
  $("rows").innerHTML = result.rows
    .map(
      (v) =>
        `<div class="line row"><button data-id="${v.id}">${v.name} ↗<br><small>${v.id} · ${v.gb} GB</small></button><span>${v.excluded ? "Excluded" : money(v.cents)}</span><button data-toggle="${v.id}" aria-label="${v.excluded ? "Restore" : "Exclude"} ${v.name}">${v.excluded ? "Restore" : "Exclude"}</button></div>`,
    )
    .join("");
  $("status").textContent =
    {
      full: "Complete · Frankfurt only. One protected volume omitted.",
      partial:
        "Partial · Dublin access denied. Frankfurt only. Select Frankfurt to return to the single-region scan.",
      unknown:
        "Partial · Legacy disk has no matching price. Its cost is unknown.",
    }[scenario.value] + (local ? " Local service." : " Saved in this browser.");
}
async function sync(next) {
  if (busy) return;
  busy = true;
  try {
    if (local) {
      const response = await fetch("/api/v1/review", {
        method: next ? "PUT" : "GET",
        body: next ? JSON.stringify({ excluded: next, revision }) : undefined,
        signal: AbortSignal.timeout(5000),
      });
      if (!response.ok)
        throw Error(
          response.status === 409
            ? "Review changed in another tab. Scan again."
            : "Service unavailable. Scan again.",
        );
      const state = await response.json();
      excluded = state.excluded || [];
      revision = state.revision;
    } else {
      if (next) localStorage.setItem("ct-v1", JSON.stringify(next));
      const saved = JSON.parse(localStorage.getItem("ct-v1") || "[]");
      excluded = Array.isArray(saved)
        ? saved.filter((id) => typeof id === "string")
        : [];
    }
    draw();
  } catch (error) {
    draw();
    $("status").textContent = "Review could not sync. " + error.message;
  } finally {
    busy = false;
  }
}
function toggle(id) {
  return sync(
    excluded.includes(id)
      ? excluded.filter((x) => x !== id)
      : [...excluded, id],
  );
}
document.addEventListener("click", async (e) => {
  const button = e.target.closest("button");
  if (!button) return;
  const { id, toggle: key } = button.dataset;
  if (key) {
    await toggle(key);
    document.querySelector('[data-toggle="' + key + '"]')?.focus();
    return;
  }
  if (!id) return;
  selected = result.rows.find((v) => v.id === id);
  $("title").textContent = selected.name;
  $("proof").textContent =
    selected.id +
    " · Frankfurt, eu-central-1\nObserved 14 June 2026 · Synthetic gp3\nAvailable · Unattached for 45 days\n\n" +
    (selected.unknown
      ? "Missing price. Omitted from subtotal."
      : selected.gb +
        " GB × $0.08 per GB-month = " +
        money(selected.cents) +
        " per month.\nFictional rate dated 14 June 2026.") +
    "\n\n" +
    (selected.excluded
      ? "Excluded from this review."
      : "Review with the owner before removing storage.");
  $("toggle").textContent = selected.excluded
    ? "Restore volume"
    : "Exclude volume";
  dialog.showModal();
});
$("close").onclick = () => dialog.close();
$("toggle").onclick = async () => {
  dialog.close();
  const parent = document.activeElement.closest("#items,#rows");
  await toggle(selected.id);
  parent
    ?.querySelector('[data-id="' + selected.id + '"]')
    ?.focus({ preventScroll: true });
};
scenario.onchange = () => {
  const u = new URL(location);
  u.searchParams.set("scenario", scenario.value);
  history.replaceState(null, "", u);
  draw();
};
$("reset").onclick = () => {
  scenario.value = "full";
  scenario.onchange();
  sync([]);
};
$("scan").onclick = async () => {
  await sync();
  $("status").focus();
  if (!matchMedia("(prefers-reduced-motion: reduce)").matches)
    $("rows").animate([{ opacity: 0.3 }, { opacity: 1 }], 450);
};
$("export").onclick = () => {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([csv(result)], { type: "text/csv" }));
  a.download = "cloudtrim.csv";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
};
draw();
sync();
