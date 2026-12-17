const inventory = [
  { id: "vol-0f218", name: "Build cache", gb: 100 },
  { id: "vol-7b450", name: "Weekly backup", gb: 50 },
  { id: "vol-8c031", name: "Archive", gb: 75, protected: true },
  { id: "vol-1d903", name: "Legacy disk", gb: 20, unknown: true },
];
export function estimate(scenario, excluded) {
  const rows = inventory
    .filter((v) => !v.protected && (!v.unknown || scenario === "unknown"))
    .map((v) => ({
      ...v,
      cents: v.unknown ? null : v.gb * 8,
      excluded: excluded.includes(v.id),
    }));
  const active = rows.filter((v) => !v.excluded && v.cents !== null);
  return {
    rows,
    count: active.length,
    total: active.reduce((a, v) => a + v.cents, 0),
    partial: scenario !== "full",
  };
}
export const money = (cents) =>
  cents === null ? "Unpriced" : "$" + (cents / 100).toFixed(2);
export function csv(result) {
  const escape = (value) =>
    '"' +
    String(value)
      .replace(/^[\s]*[=+@-]/, "'$&")
      .replaceAll('"', '""') +
    '"';
  return [
    ["resource", "GB", "USD/month", "coverage", "region", "rate_date"],
    ...result.rows
      .filter((v) => !v.excluded)
      .map((v) => [
        v.id,
        v.gb,
        v.cents === null ? "unknown" : (v.cents / 100).toFixed(2),
        result.partial ? "partial" : "complete",
        "eu-central-1",
        "2026-06-14",
      ]),
    [
      "Total",
      "",
      (result.total / 100).toFixed(2),
      result.partial ? "partial" : "complete",
      "",
      "",
    ],
  ]
    .map((row) => row.map(escape).join(","))
    .join("\r\n");
}
