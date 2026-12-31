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

const tag = "packages/ui/src/components/Tag/Tag.tsx";
const statesStory = "packages/ui/src/States.stories.tsx";

test("accepts a control that takes the shared states from another file", (t) => {
  const problems = check(t, {
    [tag]:
      'import { variants } from "../Button/variants";\nexport function Tag() { return <button />; }',
    "packages/ui/src/components/Button/variants.ts": 'cva("interactive rounded-md")',
    "packages/ui/src/components/Tag/Tag.stories.tsx": "component: Tag",
    [statesStory]: "<Tag />",
    "packages/ui/src/states.css": "&:hover {}",
  });
  assert.equal(problems, "");
});

test("accepts a component that only talks about controls, or leaves them to its child", (t) => {
  const problems = check(t, {
    [tag]:
      "/** Not interactive. Goes in a <button>. */\nexport function Tag() { return <Dialog.Close asChild {...props} />; }",
    "packages/ui/src/components/Tag/Tag.stories.tsx": "component: Tag",
  });
  assert.equal(problems, "");
});

test("rejects a control that is missing from the States story", (t) => {
  const problems = check(t, {
    [tag]: 'export function Tag() { return <button className="interactive" />; }',
    [statesStory]: "<TagList />",
  });
  assert.match(problems, /Tag\.tsx: must be shown in every state/);
});

for (const control of ["<button />", "<Menu.Item>", "<Switch.Root />"]) {
  test(`rejects ${control} without the shared states`, (t) => {
    const problems = check(t, {
      [tag]: `export function Tag() { return ${control}; }`,
      "packages/ui/src/components/Tag/Other.tsx": 'cva("interactive")',
    });
    assert.match(problems, /Tag\.tsx: a control must use the class interactive/);
  });
}

for (const css of [
  "a:hover { color: red }",
  'a[aria-current="page"] { color: red }',
  "a { @apply p-2 hover:bg-tint; }",
  "a { @variant hover { color: red } }",
]) {
  test(`rejects a state in another style sheet: ${css}`, (t) => {
    assert.match(check(t, { "apps/web/src/index.css": css }), /index\.css: states are shared/);
  });
}

test("rejects raw values outside the tokens file", (t) => {
  assert.match(check(t, { "apps/web/src/index.css": "a { margin: 3px }" }), /index\.css:1: raw/);
});

test("accepts asChild after an arrow function, and a file input before a comment", (t) => {
  const problems = check(t, {
    [tag]: `export function Tag({ onOpen, children }) {
  return (
    <div>
      <Dialog.Trigger onClick={() => onOpen()} asChild>{children}</Dialog.Trigger>
      <input type="file" accept="image/*" className="interactive" />
      {/* Shown once a picture is chosen. */}
    </div>
  );
}`,
    "packages/ui/src/components/Tag/Tag.stories.tsx": "component: Tag",
    [statesStory]: "<Tag />",
  });
  assert.equal(problems, "");
});

test("rejects the states that Radix sets, but not whether something is open", (t) => {
  const css = "packages/ui/src/styles.css";
  assert.match(check(t, { [css]: '.tab[data-state="active"] {}' }), /states are shared/);
  assert.equal(check(t, { [css]: '.tab[data-state="closed"] {}' }), "");
});
