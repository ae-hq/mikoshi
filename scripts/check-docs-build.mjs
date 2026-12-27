// Checks the built docs: every page shows its version and commit, and every
// internal link leads to a page and an anchor that exist.
//
// Usage: node scripts/check-docs-build.mjs <dist folder> <base path>
import { existsSync, globSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const ORIGIN = "https://docs.invalid";

export function checkDocs(dist, base) {
  const { commit, version } = JSON.parse(readFileSync(path.join(dist, "version.json"), "utf8"));
  const pages = new Map(
    globSync("**/*.html", { cwd: dist }).map((file) => [
      file,
      readFileSync(path.join(dist, file), "utf8"),
    ]),
  );
  const problems = [];
  if (pages.size === 0) problems.push(`${dist}: no page was built`);

  for (const [file, html] of pages) {
    if (!html.includes(`Version ${version} `)) problems.push(`${file}: does not show the version`);
    if (!html.includes(`/commit/${commit}"`)) problems.push(`${file}: does not show the commit`);

    const pageUrl = new URL(`${base}/${file.replace(/index\.html$/, "")}`, ORIGIN);
    for (const [, href] of html.matchAll(/<a\s[^>]*?href="([^"]+)"/g)) {
      const url = new URL(href.replaceAll("&amp;", "&"), pageUrl);
      const isInternal = url.origin === ORIGIN;
      const isOtherVersion = [`/mikoshi/`, `/mikoshi/next/`].includes(url.pathname);
      if (!isInternal || (isOtherVersion && url.pathname !== `${base}/`)) continue;
      const problem = brokenLink(url);
      if (problem) problems.push(`${file}: ${href} ${problem}`);
    }
  }
  return problems;

  function brokenLink(url) {
    if (!url.pathname.startsWith(`${base}/`)) return "leaves this version of the docs";
    let target = decodeURIComponent(url.pathname.slice(base.length + 1));
    const absolute = path.join(dist, target);
    if (existsSync(absolute) && statSync(absolute).isDirectory()) {
      target = path.join(target, "index.html");
    }
    if (!existsSync(path.join(dist, target))) return "does not exist";
    const anchor = decodeURIComponent(url.hash.slice(1));
    const html = pages.get(target);
    if (anchor && html && !html.includes(`id="${anchor}"`)) return "points to a missing anchor";
    return undefined;
  }
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [dist, base] = process.argv.slice(2);
  const problems = checkDocs(dist, base);
  problems.forEach((problem) => console.error(problem));
  process.exitCode = problems.length === 0 ? 0 : 1;
}
