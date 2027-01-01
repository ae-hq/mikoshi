import assert from "node:assert/strict";
import { test } from "node:test";

import { ESLint } from "eslint";

const eslint = new ESLint();

// Existing files, because type-aware rules need a file of the project.
const page = "apps/web/src/features/home/pages/HomePage.tsx";
const app = "apps/web/src/App.tsx";
const ui = "packages/ui/src/components/Badge/Badge.tsx";

async function rulesBrokenBy(code, filePath) {
  const [result] = await eslint.lintText(code, { filePath });
  return result.messages.map(({ ruleId, message }) => `${ruleId}: ${message}`).join("\n");
}

const cases = [
  [
    "two components in one file",
    ui,
    "export function A() { return null; }\nexport function B() { return null; }",
    /One component per file/,
  ],
  [
    "a private second component",
    page,
    "function A() { return null; }\nexport function B() { return <A />; }",
    /One component per file/,
  ],
  ["an arrow function component", ui, "export const Tag = () => null;", /Declare components with/],
  [
    "an inline style",
    app,
    "export function App() { return <main style={{ margin: 1 }} />; }",
    /No inline style/,
  ],
  ["a color in code", app, 'export const color = "#ff0000";', /No hardcoded color/],
  [
    "an arbitrary size",
    app,
    'export function App() { return <main className="w-[13px]" />; }',
    /No hardcoded value/,
  ],
  [
    "a color that is not a token",
    app,
    'export function App() { return <main className="bg-red-500" />; }',
    /no-unknown-classes/,
  ],
  [
    "a component with its own hover",
    ui,
    'export function Badge() { return <span className="hover:bg-tint" />; }',
    /States are shared/,
  ],
  [
    "a state hidden behind another variant",
    ui,
    "export const classes = `p-2 sm:group-focus-within:bg-tint`;",
    /States are shared/,
  ],
  [
    "a state of a named group",
    ui,
    'export function Badge() { return <span className="group-hover/nav-item:bg-tint" />; }',
    /States are shared/,
  ],
  [
    "a state that a library sets",
    ui,
    'export function Badge() { return <span className="data-highlighted:bg-tint" />; }',
    /States are shared/,
  ],
  [
    "a shadow",
    ui,
    'export function Badge() { return <span className="shadow-lg" />; }',
    /Nothing has a shadow/,
  ],
  [
    "a line of another width",
    ui,
    'export function Badge() { return <span className="border-4" />; }',
    /Lines have one width/,
  ],
  [
    "a layer out of order",
    ui,
    'export function Badge() { return <span className="z-50!" />; }',
    /Layers are ordered/,
  ],
  [
    "a hardcoded value outside a component",
    "packages/ui/src/components/Button/buttonVariants.ts",
    'import { cva } from "class-variance-authority";\nexport const buttonVariants = cva("w-[13px]");',
    /No hardcoded value/,
  ],
  ["another icon set in the app", app, 'import "lucide-react";', /belong to packages\/ui/],
  [
    "markup in a page",
    page,
    "export function HomePage() { return <div />; }",
    /Pages only assemble/,
  ],
  [
    "a network call in a component",
    app,
    'export function App() { void fetch("/x"); return null; }',
    /api folder/,
  ],
  [
    "a network call in the design system",
    ui,
    'export function Badge() { void fetch("/x"); return null; }',
    /know nothing about the product/,
  ],
  [
    "text in the design system",
    ui,
    "export function Badge() { return <span>Online</span>; }",
    /hold no text/,
  ],
  [
    "a label in the design system",
    ui,
    'export function Badge() { return <span aria-label="Online" />; }',
    /hold no text/,
  ],
  [
    "a product import in the design system",
    ui,
    'import "@mikoshi/web";',
    /cannot depend on the product/,
  ],
  ["a UI library in the app", app, 'import "radix-ui";', /belong to packages\/ui/],
  ["an import from another feature", page, 'import "../../team/hooks/useTeam";', /another feature/],
  ["an API import in a page", page, 'import "../api/home";', /Fetch data in a hook/],
  ["any", app, "export const x: any = 1;", /no-explicit-any/],
  [
    "an image without alternative text",
    app,
    'export function App() { return <img src="/a.png" />; }',
    /alt-text/,
  ],
];

for (const [name, filePath, code, expected] of cases) {
  test(`lint rejects ${name}`, async () => {
    assert.match(await rulesBrokenBy(code, filePath), expected);
  });
}
