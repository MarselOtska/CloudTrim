import { cpSync, copyFileSync } from "node:fs";
cpSync("web", "dist", { recursive: true });
const font = "node_modules/@fontsource-variable/dm-sans/";
copyFileSync(font + "files/dm-sans-latin-wght-normal.woff2", "dist/dm.woff2");
copyFileSync(font + "LICENSE", "dist/font-license.txt");
import { readFileSync, writeFileSync } from "node:fs";
for (const [file, out] of Object.entries({
  "gsap/dist/gsap.min.js": "gsap.js",
  "gsap/dist/ScrollTrigger.min.js": "trigger.js",
  "lenis/dist/lenis.min.js": "lenis.js",
  "lenis/LICENSE": "lenis-license.txt",
  "@fontsource-variable/instrument-sans/files/instrument-sans-latin-wght-normal.woff2":
    "display.woff2",
  "@fontsource/ibm-plex-mono/files/ibm-plex-mono-latin-400-normal.woff2":
    "mono.woff2",
  "@fontsource/ibm-plex-mono/LICENSE": "mono-license.txt",
  "@fontsource-variable/instrument-sans/LICENSE": "display-license.txt",
}))
  copyFileSync("node_modules/" + file, "dist/" + out);
cpSync("dist", "docs", { recursive: true });
writeFileSync(
  "docs/reports.html",
  readFileSync("web/reports.html", "utf8").replace(
    "<head>",
    '<head><meta name="fixture" content="synthetic">',
  ),
);
