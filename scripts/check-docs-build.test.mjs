import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { test } from "node:test";

import { checkDocs } from "./check-docs-build.mjs";

const footer = 'Version 1.0.0 <a href="https://github.com/o/r/commit/abc">abc</a>';

function check(t, pages) {
  const dist = mkdtempSync(path.join(tmpdir(), "docs-"));
  t.after(() => rmSync(dist, { recursive: true }));
  writeFileSync(path.join(dist, "version.json"), '{"version":"1.0.0","commit":"abc"}');
  for (const [file, html] of Object.entries(pages)) {
    mkdirSync(path.join(dist, path.dirname(file)), { recursive: true });
    writeFileSync(path.join(dist, file), html);
  }
  return checkDocs(dist, "/mikoshi/next").join("\n");
}

test("accepts valid pages and links", (t) => {
  const problems = check(t, {
    "index.html": `<a href="guide/#start">x</a><a href="/mikoshi/">stable</a>${footer}`,
    "guide/index.html": `<h2 id="start"></h2><a href="../">home</a>${footer}`,
  });
  assert.equal(problems, "");
});

test("rejects a page without its version and commit", (t) => {
  const problems = check(t, { "index.html": "<p>Hello</p>" });
  assert.match(problems, /does not show the version/);
  assert.match(problems, /does not show the commit/);
});

test("rejects broken links and anchors", (t) => {
  const problems = check(t, {
    "index.html": `<a href="nope/">x</a><a href="#nope">y</a><a href="/other/">z</a>${footer}`,
  });
  assert.match(problems, /nope\/ does not exist/);
  assert.match(problems, /#nope points to a missing anchor/);
  assert.match(problems, /\/other\/ leaves this version/);
});

test("rejects an empty build", (t) => {
  assert.match(check(t, {}), /no page was built/);
});
