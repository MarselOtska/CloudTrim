import { test } from "node:test";
import assert from "node:assert/strict";
import { reconcile } from "../web/billing.js";
const rows =
  "account,region,volume,month,usd\nStudio,eu,vol-1,2025-12,8.05\nStudio,eu,vol-1,2026-01,0";
const volumes = [{ Region: "eu", Volume: "vol-1" }];
test("charges reconcile across years without rounding", () =>
  assert.equal(reconcile(rows, "Studio", volumes).change, -805));
test("ambiguous evidence is rejected", () => {
  for (const bad of [
    rows.replace("Studio", "Other"),
    rows.replace("2026-01", "2026-03"),
    rows + "\n" + rows.split("\n")[1],
    rows.replace("8.05", "8.005"),
    rows.replace("vol-1", "vol-2"),
  ])
    assert.throws(() => reconcile(bad, "Studio", volumes));
});
