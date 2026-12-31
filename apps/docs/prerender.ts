// Writes every page as HTML after "vite build", so that the docs can be read
// before the scripts load, without them, and by search engines.
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";

import { createServer } from "vite";

import { commit, version } from "./build.ts";

type Renderer = typeof import("./src/render.tsx");

const vite = await createServer({ server: { middlewareMode: true }, appType: "custom" });
const { paths, render } = (await vite.ssrLoadModule("/src/render.tsx")) as Renderer;
const template = readFileSync("dist/index.html", "utf8");

function write(file: string, pagePath: string) {
  const { title, description, html } = render(pagePath);
  const page = template
    .replace("<title>Mikoshi docs</title>", () => `<title>${title}</title>`)
    .replace('name="description" content=""', () => `name="description" content="${description}"`)
    .replace("<!--page-->", () => html);
  mkdirSync(path.dirname(file), { recursive: true });
  writeFileSync(file, page);
}

for (const pagePath of paths) write(path.join("dist", pagePath, "index.html"), pagePath);
write("dist/404.html", "404");
// Read by scripts/verify-deployment.mjs to compare the docs with the running app.
writeFileSync("dist/version.json", JSON.stringify({ version, commit }));
await vite.close();
