import { test } from "node:test";
import assert from "node:assert/strict";
import { estimate, csv } from "../web/domain.js";
test("protected and excluded volumes never inflate the total", () => {
  assert.equal(estimate("full", []).total, 1200);
  assert.equal(estimate("full", ["vol-7b450"]).total, 800);
  assert.equal(estimate("full", ["vol-7b450", "vol-0f218"]).total, 0);
  assert(!csv(estimate("full", [])).includes("vol-8c031"));
});
test("partial exports retain coverage and unknowns", () => {
  assert.match(csv(estimate("partial", [])), /partial/);
  const result = estimate("unknown", []);
  assert.equal(result.total, 1200);
  assert.match(csv(result), /unknown/);
  result.rows[0].id = "=2+2";
  assert.match(csv(result), /'=2/);
});
