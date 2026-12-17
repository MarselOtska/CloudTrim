import { cpSync, copyFileSync } from "node:fs";
cpSync("web", "dist", { recursive: true });
const font = "node_modules/@fontsource-variable/dm-sans/";
copyFileSync(font + "files/dm-sans-latin-wght-normal.woff2", "dist/dm.woff2");
copyFileSync(font + "LICENSE", "dist/font-license.txt");
cpSync("dist", "docs", { recursive: true });
