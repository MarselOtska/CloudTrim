import { chromium } from "playwright";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
const browser = await chromium.launch({ channel: "chrome" });
try {
  for (const width of [1440, 390]) {
    const page = await browser.newPage({
      viewport: { width, height: width === 390 ? 844 : 900 },
      reducedMotion: "reduce",
    });
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto(process.env.DEMO_URL || "http://127.0.0.1:8417/", {
      waitUntil: "networkidle",
    });
    page.setDefaultTimeout(4000);
    await page.locator("#reset").click();
    await page.getByText("$12.00 / month", { exact: true }).waitFor();
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.screenshot({ path: "screenshots/" + width + ".png" });
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    await page.locator("#items button").last().click();
    await page.locator("#toggle").click();
    await page.getByText("$8.00 / month", { exact: true }).waitFor();
    await page.reload({ waitUntil: "networkidle" });
    assert.equal(await page.locator("#amount").innerText(), "$8.00");
    const download = page.waitForEvent("download");
    await page.locator("#export").click();
    const report = readFileSync(await (await download).path(), "utf8");
    assert(report.includes('"8.00"') && !report.includes("vol-7b450"));
    await page.locator("#scenario").selectOption("unknown");
    assert.match(await page.locator("#status").innerText(), /Partial/);
    await page.locator("#reset").click();
    await page.getByText("$12.00 / month", { exact: true }).waitFor();
    await page.goto(new URL("reports.html", page.url()).href);
    await page.getByText("$144.00", { exact: true }).waitFor();
    await page.locator("#example").click();
    assert.match(
      await page.locator("#comparison").innerText(),
      /Billed change -\$8.00/,
    );
    await page.locator("#list input").last().uncheck();
    assert.equal(await page.locator("#comparison").innerText(), "");
    assert.equal(await page.locator("#monthly").innerText(), "$8.00");
    await page.locator("#privacy").click();
    assert(!(await page.locator("#list").innerText()).includes("vol-"));
    await page.locator("#account").selectOption({ index: 1 });
    assert.match(await page.locator("#coverage").innerText(), /Partial/);
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    assert.deepEqual(errors, []);
    console.log(width, "passed");
  }
} finally {
  await browser.close();
}
