import eslintReact from "@eslint-react/eslint-plugin";
import js from "@eslint/js";
import tailwind from "eslint-plugin-better-tailwindcss";
import jsxA11y from "eslint-plugin-jsx-a11y-x";
import { defineConfig, globalIgnores } from "eslint/config";
import globals from "globals";
import tseslint from "typescript-eslint";

// The front-end rules of CONTRIBUTING.md. scripts/frontend-rules.test.mjs checks
// that each one still catches what it is meant to catch.

const component = [
  "FunctionDeclaration[id.name=/^[A-Z]/]",
  "ClassDeclaration",
  "ExportNamedDeclaration:has(> FunctionDeclaration[id.name=/^[A-Z]/], > ClassDeclaration)",
].join(", ");

const everywhere = [
  {
    selector: `Program > :matches(${component}) ~ :matches(${component})`,
    message: "One component per file.",
  },
  {
    selector:
      "VariableDeclarator[id.name=/^[A-Z][a-z]/] > :matches(ArrowFunctionExpression, FunctionExpression)",
    message: "Declare components with `function Name() {}`.",
  },
  {
    selector: "JSXAttribute[name.name='style']",
    message: "No inline style. Use classes built on the design tokens.",
  },
  {
    selector:
      ":matches(Literal[value=/#[0-9a-f]{3,8}\\b/i], Literal[value=/\\b(rgb|hsl|oklch)a?\\(/])",
    message: "No hardcoded color. Add a token to packages/ui/src/tokens.css.",
  },
];

const inPages = [
  {
    selector: "JSXOpeningElement > JSXIdentifier.name[name=/^[a-z]/]",
    message: "Pages only assemble components. Move this markup to a component.",
  },
];

const inUi = [
  {
    selector: "JSXText[value=/\\S/]",
    message: "Generic components hold no text. Take it as a prop.",
  },
  {
    selector:
      "JSXAttribute[name.name=/^(aria-label|aria-description|title|alt|placeholder|label)$/] > Literal",
    message: "Generic components hold no text. Take it as a prop.",
  },
];

const network = ["fetch", "WebSocket", "EventSource", "XMLHttpRequest"];
const storage = ["localStorage", "sessionStorage", "indexedDB"];

const restrictGlobals = (names, message) => ["error", ...names.map((name) => ({ name, message }))];

const genericUiPackages = {
  group: ["radix-ui", "@radix-ui/*", "class-variance-authority"],
  message: "Generic UI components belong to packages/ui.",
};

export default defineConfig(
  globalIgnores(["internal/docs/site", "**/dist/", "**/storybook-static/", "**/.astro/", "docs/"]),
  js.configs.recommended,
  { files: ["**/*.{js,mjs}"], languageOptions: { globals: globals.node } },
  {
    files: ["**/*.{ts,tsx}"],
    extends: [tseslint.configs.strictTypeChecked, tseslint.configs.stylisticTypeChecked],
    languageOptions: { parserOptions: { projectService: true } },
    rules: { "@typescript-eslint/consistent-type-definitions": ["error", "type"] },
  },
  {
    files: ["{apps,packages}/**/*.tsx"],
    extends: [
      eslintReact.configs["strict-type-checked"],
      jsxA11y.configs.strict,
      tailwind.configs["recommended-error"],
    ],
    languageOptions: { globals: globals.browser },
    settings: { "better-tailwindcss": { cwd: "packages/ui", entryPoint: "src/styles.css" } },
    rules: {
      // The base layer sets classes in one long string on purpose.
      "better-tailwindcss/enforce-consistent-line-wrapping": "off",
      "better-tailwindcss/no-restricted-classes": [
        "error",
        {
          restrict: [
            {
              pattern: "^.*\\[.+\\].*$",
              message: "No hardcoded value. Use a token of packages/ui/src/tokens.css.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["{apps,packages}/*/src/**/*.{ts,tsx}"],
    ignores: ["**/*.{test,stories}.tsx"],
    rules: { "no-restricted-syntax": ["error", ...everywhere] },
  },
  {
    files: ["packages/ui/src/**/*.{ts,tsx}"],
    ignores: ["**/*.{test,stories}.tsx"],
    rules: {
      "no-restricted-syntax": ["error", ...everywhere, ...inUi],
      "no-restricted-globals": restrictGlobals(
        [...network, ...storage],
        "Generic components know nothing about the product.",
      ),
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            { group: ["@mikoshi/*"], message: "packages/ui cannot depend on the product." },
          ],
        },
      ],
    },
  },
  {
    files: ["apps/web/src/**/*.{ts,tsx}"],
    rules: { "no-restricted-imports": ["error", { patterns: [genericUiPackages] }] },
  },
  {
    files: ["apps/web/src/**/*.{ts,tsx}"],
    ignores: ["**/api/**"],
    rules: {
      "no-restricted-globals": restrictGlobals(
        network,
        "Call the network from the api folder of a feature.",
      ),
    },
  },
  {
    files: ["apps/web/src/features/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            genericUiPackages,
            { group: ["../../*"], message: "A feature cannot import from another feature." },
          ],
        },
      ],
    },
  },
  {
    files: ["apps/web/src/features/**/*.tsx"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            genericUiPackages,
            { group: ["../../*"], message: "A feature cannot import from another feature." },
            { group: ["../api/*"], message: "Fetch data in a hook, not in a display component." },
          ],
        },
      ],
    },
  },
  {
    files: ["apps/web/src/features/*/pages/**/*.tsx"],
    ignores: ["**/*.test.tsx"],
    rules: { "no-restricted-syntax": ["error", ...everywhere, ...inPages] },
  },
);
