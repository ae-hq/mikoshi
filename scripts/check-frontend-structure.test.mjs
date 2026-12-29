import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { test } from "node:test";

import { checkStructure } from "./check-frontend-structure.mjs";

function check(t, files) {
  const root = mkdtempSync(path.join(tmpdir(), "structure-"));
  t.after(() => rmSync(root, { recursive: true }));
  for (const [file, content] of Object.entries(files)) {
    mkdirSync(path.join(root, path.dirname(file)), { recursive: true });
    writeFileSync(path.join(root, file), content);
  }
  return checkStructure(root).join("\n");
}

test("accepts a valid structure", (t) => {
  const problems = check(t, {
    "packages/ui/src/tokens.css": "--color-a: #fff;",
    "packages/ui/src/components/Tag/Tag.tsx": "export function Tag() {}",
    "packages/ui/src/components/Tag/Tag.stories.tsx": "component: Tag",
    "apps/web/src/features/team/hooks/useTeam.ts": "",
  });
  assert.equal(problems, "");
});

test("rejects a component named differently from its file", (t) => {
  const file = "apps/web/src/features/team/pages/TeamPage.tsx";
  assert.match(check(t, { [file]: "export function Other() {}" }), /component named TeamPage/);
});

test("rejects a design system component without a story", (t) => {
  const file = "packages/ui/src/components/Tag/Tag.tsx";
  assert.match(check(t, { [file]: "export function Tag() {}" }), /must be shown in/);
});

test("rejects a file outside the feature folders", (t) => {
  assert.match(check(t, { "apps/web/src/features/team/utils/x.ts": "" }), /must be in pages/);
});

test("rejects raw values outside the tokens file", (t) => {
  assert.match(check(t, { "apps/web/src/index.css": "a { margin: 3px }" }), /index\.css:1: raw/);
});
