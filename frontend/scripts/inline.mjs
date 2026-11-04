import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const root = fileURLToPath(new URL("../dist/", import.meta.url));
const indexPath = join(root, "index.html");
let html = readFileSync(indexPath, "utf8");

function assetPath(reference) {
  return join(root, reference.replace(/^\.?\//, ""));
}

html = html.replace(/<script[^>]*\bsrc="([^"]+)"[^>]*><\/script>/g, (_match, src) => {
  const code = readFileSync(assetPath(src), "utf8");
  return `<script type="module">${code.replace(/<\/script>/gi, "<\\/script>")}</script>`;
});

html = html.replace(/<link[^>]*\brel="stylesheet"[^>]*>/g, (match) => {
  const href = /href="([^"]+)"/.exec(match)?.[1];
  if (!href) return match;
  const css = readFileSync(assetPath(href), "utf8");
  return `<style>${css}</style>`;
});

html = html.replace(/<link[^>]*\brel="modulepreload"[^>]*>/g, "");
writeFileSync(indexPath, html);

const assets = join(root, "assets");
if (existsSync(assets)) {
  rmSync(assets, { recursive: true, force: true });
}

if (/<(script|link)[^>]+(src|href)="(?!data:)/.test(html)) {
  console.warn("zare: warning: the frontend still references an external asset");
}
