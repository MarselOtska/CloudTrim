import { reconcile } from "./billing.js";
const $ = (id) => document.getElementById(id);
const sample = !location.pathname.endsWith("/private.html");
const usd = (c) =>
  new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(
    c / 100,
  );
let data = [],
  masked = false,
  excluded = new Set();
function options(id, values) {
  $(id).replaceChildren(
    ...values.map(([value, label]) => new Option(label, value)),
  );
}
function accounts() {
  const previous = $("account").value;
  options(
    "account",
    [...new Set(data.map((s) => s.Account))].map((a, i) => [
      a,
      masked ? "Account " + (i + 1) : a,
    ]),
  );
  if (previous) $("account").value = previous;
}
function dates() {
  const scans = data
    .filter((s) => s.Account === $("account").value)
    .sort(
      (a, b) =>
        Date.parse(b.Report.ObservedAt) - Date.parse(a.Report.ObservedAt),
    );
  options(
    "date",
    scans.map(({ Report: r }) => [
      r.ID,
      new Date(r.ObservedAt).toISOString().slice(0, 19).replace("T", " ") +
        " UTC",
    ]),
  );
  regions();
}
function historyForAccount() {
  return data
    .filter((s) => s.Account === $("account").value)
    .map((s) => s.Report)
    .sort((a, b) => Date.parse(b.ObservedAt) - Date.parse(a.ObservedAt));
}
function current() {
  return historyForAccount().find((r) => r.ID === $("date").value);
}
function regions() {
  excluded.clear();
  options("region", [
    ["", "All regions"],
    ...[...new Set(current().Findings.map((f) => f.Region))].map((v) => [v, v]),
  ]);
  render();
}
const key = (f) => f.Region + "/" + f.Volume;
const visible = (r) =>
  r.Findings.filter(
    (f) => !$("region").value || $("region").value === f.Region,
  );
const sum = (rows) => rows.reduce((s, f) => s + (f.MonthlyUSDCents ?? 0), 0);
const name = (f, i) => (masked ? "Volume " + (i + 1) : f.Volume);
function totals() {
  $("comparison").textContent = "";
  $("charges").value = "";
  const r = current(),
    history = historyForAccount(),
    prior = history[history.indexOf(r) + 1];
  const chosen = visible(r).filter((f) => !excluded.has(key(f)));
  const unavailable =
    r.Partial &&
    !chosen.some((f) => f.MonthlyUSDCents != null) &&
    (chosen.length > 0 || r.Missed.length > 0);
  const amount = sum(chosen);
  $("monthly").textContent = unavailable ? "Unknown" : usd(amount);
  $("annual").textContent = unavailable ? "Unknown" : usd(amount * 12);
  const comparable =
    prior &&
    !prior.Partial &&
    !r.Partial &&
    (!$("region").value || visible(prior).length);
  $("change").textContent = comparable
    ? usd(sum(visible(r)) - sum(visible(prior)))
    : "—";
  $("coverage").textContent =
    (r.Partial ? "Partial coverage. " : "Complete scan. ") +
    (r.Missed.length ? "Missed " + r.Missed.join(", ") + ". " : "") +
    chosen.length +
    " selected · " +
    chosen.filter((f) => f.MonthlyUSDCents == null).length +
    " unpriced. Annualized at 12 identical months. Inventory change compares unedited subtotals with the previous complete pair of scans.";
}
function render() {
  const r = current(),
    rows = visible(r);
  $("list").replaceChildren();
  if (!rows.length)
    $("list").textContent = "No qualifying volumes in the available inventory.";
  rows.forEach((f, i) => {
    const label = document.createElement("label"),
      box = document.createElement("input"),
      title = document.createElement("span"),
      detail = document.createElement("small"),
      amount = document.createElement("b");
    box.type = "checkbox";
    box.checked = !excluded.has(key(f));
    box.onchange = () => {
      if (box.checked) excluded.delete(key(f));
      else excluded.add(key(f));
      totals();
    };
    title.textContent = name(f, i);
    detail.textContent = [
      f.Region,
      f.Class,
      f.GiB + " GiB",
      f.MonthlyUSDCents == null
        ? "Price unavailable"
        : f.CatalogMicros
          ? "$" + f.CatalogMicros / 1000000 + " / GiB-month · AWS catalog"
          : usd(r.Rate.CentsPerGiBMonth) + " / GiB-month",
      "Created " + f.CreatedAt.slice(0, 10),
    ].join(" · ");
    title.append(detail);
    amount.textContent =
      f.MonthlyUSDCents == null ? "Unpriced" : usd(f.MonthlyUSDCents);
    label.append(box, title, amount);
    $("list").append(label);
  });
  $("note").textContent =
    (r.Rate.CentsPerGiBMonth
      ? "Rate dated " + r.Rate.AsOf.slice(0, 10) + ". "
      : r.Findings.some((f) => f.CatalogMicros)
        ? "AWS catalog queried at scan time. "
        : "No configured rate. ") +
    "Available when observed. Creation date does not establish continuous idle time. Estimates exclude IOPS and throughput. Actual savings require billing evidence.";
  totals();
}
$("account").onchange = dates;
$("date").onchange = regions;
$("region").onchange = render;
$("privacy").onclick = () => {
  masked = !masked;
  $("privacy").textContent = masked ? "Show IDs" : "Hide IDs";
  $("privacy").setAttribute("aria-pressed", masked);
  if (data.length) {
    accounts();
    render();
  }
};
$("reset").onclick = () => {
  excluded.clear();
  render();
};
$("print").onclick = () => window.print();
$("csv").onclick = () => {
  const r = current(),
    rows = [
      ["volume", "region", "GiB", "monthly_USD", "coverage", "observed_utc"],
    ];
  visible(r).forEach((f, i) => {
    if (!excluded.has(key(f)))
      rows.push([
        name(f, i),
        f.Region,
        f.GiB,
        f.MonthlyUSDCents == null
          ? "unknown"
          : (f.MonthlyUSDCents / 100).toFixed(2),
        r.Partial ? "partial" : "complete",
        r.ObservedAt,
      ]);
  });
  rows.push([
    "Total",
    "",
    "",
    (sum(visible(r).filter((f) => !excluded.has(key(f)))) / 100).toFixed(2),
    r.Partial ? "partial" : "complete",
    r.ObservedAt,
  ]);
  const csv = rows
    .map((row) =>
      row
        .map(
          (v) =>
            '"' +
            String(v)
              .replace(/^\s*[=+@-]/, "'$&")
              .replaceAll('"', '""') +
            '"',
        )
        .join(","),
    )
    .join("\r\n");
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([csv], { type: "text/csv" }));
  a.download = "storage-review.csv";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
};
async function load() {
  $("retry").hidden = true;
  $("source").textContent = sample
    ? "SYNTHETIC INVENTORY / FICTIONAL RATES"
    : "PRIVATE INVENTORY / READ ONLY";
  try {
    const response = await fetch(sample ? "sample.json" : "/api/v1/snapshots", {
      cache: "no-store",
      signal: AbortSignal.timeout(10000),
    });
    if (!response.ok) throw Error();
    data = await response.json();
    $("status").textContent = data.length
      ? "Compare scans and model monthly storage costs."
      : "No reports yet. Check the scheduled scanner.";
    if (data.length) {
      accounts();
      dates();
      $("workspace").hidden = false;
    } else $("retry").hidden = false;
  } catch {
    $("status").textContent =
      "Reports unavailable. Check your connection and account access.";
    $("retry").hidden = false;
  }
}
$("logout").hidden = sample || location.protocol !== "https:";
$("upload").hidden = sample;
$("example").hidden = !sample;
if (sample)
  $("billingHelp").textContent =
    "Compare fictional June and July charges for the selected volumes. The backup charge stayed constant.";
function compare(text) {
  try {
    const selected = visible(current()).filter((f) => !excluded.has(key(f)));
    const result = reconcile(text, $("account").value, selected);
    $("comparison").textContent =
      result.before +
      " · " +
      usd(result.first) +
      " → " +
      result.after +
      " · " +
      usd(result.last) +
      " | Billed change " +
      usd(result.change) +
      ".";
  } catch (e) {
    $("comparison").textContent = e.message;
  }
}
$("example").onclick = () => {
  const id = $("account").value;
  const charges =
    id === "Studio"
      ? [
          ["vol-0f218", 8, 0],
          ["vol-7b450", 4, 4],
          ["vol-921fa", 6, 0],
        ]
      : [
          ["vol-2a108", 19.2, 15],
          ["vol-0cf52", 6.4, 6.4],
          ["vol-921fa", 6, 0],
        ];
  compare(
    "account,region,volume,month,usd\n" +
      charges
        .flatMap(([v, a, b]) => [
          id + ",eu-central-1," + v + ",2026-06," + a,
          id + ",eu-central-1," + v + ",2026-07," + b,
        ])
        .join("\n"),
  );
};
$("charges").onchange = async () => {
  const file = $("charges").files[0];
  if (!file) return;
  if (file.size > 2000000) {
    $("comparison").textContent = "Choose a CSV smaller than 2 MB.";
    return;
  }
  try {
    const text = await file.text();
    if ($("charges").files[0] === file) compare(text);
  } catch {
    $("comparison").textContent = "Could not read the file.";
  }
};
$("retry").onclick = load;
load();
