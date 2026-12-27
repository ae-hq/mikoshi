import assert from "node:assert/strict";
import { test } from "node:test";

import { checkPolicy } from "./check-pr-policy.mjs";

const check = (pullRequest) =>
  checkPolicy({
    title: "feat: add a command",
    body: "",
    labels: [],
    base: "develop",
    head: "feat/command",
    isFork: false,
    files: ["README.md"],
    ...pullRequest,
  }).join("\n");

const code = "internal/cli/cli.go";
const docs = "docs/src/content/docs/reference/cli.md";
const labels = ["docs-not-needed"];

test("accepts a user-facing change with docs", () => {
  assert.equal(check({ files: [code, docs] }), "");
});

test("accepts tests and the design system without docs", () => {
  const files = ["internal/cli/cli_test.go", "packages/ui/src/index.ts"];
  assert.equal(check({ files }), "");
});

for (const file of [code, "cmd/mikoshi/main.go", "apps/web/src/App.tsx", "apps/web/index.html"]) {
  test(`rejects a change to ${file} without docs`, () => {
    assert.match(check({ files: [file] }), /docs\/ was not updated/);
  });
}

test("accepts the label with a reason", () => {
  for (const body of [
    "Docs not needed because: internal rename only",
    "<!-- one -->\nText\n<!-- two -->\nDocs not needed because: internal rename only",
  ]) {
    assert.equal(check({ files: [code], labels, body }), "");
  }
});

test("rejects the label without a reason", () => {
  for (const body of [
    "",
    "Docs not needed because:",
    "<!-- Docs not needed because: hidden text -->",
    "<!<!-- a -->-- Docs not needed because: hidden text -->",
    "<!-- never closed\nDocs not needed because: hidden text",
  ]) {
    assert.match(check({ files: [code], labels, body }), /needs a reason/);
  }
});

test("rejects a reason without the label", () => {
  const body = "Docs not needed because: internal rename only";
  assert.match(check({ files: [code], body }), /docs\/ was not updated/);
});

test("rejects a title that is not a Conventional Commit", () => {
  for (const title of ["Add a command", "feat:", "feature: add a command"]) {
    assert.match(check({ title }), /Conventional Commits/);
  }
});

test("requires the changelog on main", () => {
  const release = { base: "main", head: "develop", title: "chore(release): 1.0.0" };
  assert.match(check(release), /CHANGELOG\.md/);
  assert.equal(check({ ...release, files: ["CHANGELOG.md"] }), "");
});

test("accepts only develop into main", () => {
  const files = ["CHANGELOG.md"];
  assert.match(check({ base: "main", files }), /Only develop/);
  assert.match(check({ base: "main", head: "develop", isFork: true, files }), /Only develop/);
});
