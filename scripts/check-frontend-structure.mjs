// Checks the front-end rules that ESLint cannot see, because they are about
// files rather than code.
import { existsSync, globSync, readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const FEATURE_FOLDERS = ["pages", "components", "hooks", "api"];
const TOKENS = "packages/ui/src/tokens.css";
const STATES = "packages/ui/src/states.css";
const STATES_STORY = "packages/ui/src/States.stories.tsx";
const STATE_NAMES =
  "hover|focus|focus-visible|focus-within|active|enabled|disabled|checked|indeterminate|invalid|user-invalid";
const STATE_ATTRIBUTES =
  "aria-(?:busy|checked|current|disabled|invalid|pressed|selected)|data-(?:active|checked|disabled|highlighted|pressed|selected)|data-state=[\"']?(?:active|checked|indeterminate|on)|disabled";
const STATE_SELECTOR = new RegExp(
  [
    `:(?:${STATE_NAMES})\\b`,
    `\\[(?:${STATE_ATTRIBUTES})\\b`,
    `@apply[^;]*[\\s:-](?:${STATE_NAMES}|${STATE_ATTRIBUTES})(?:/[\\w-]+)?:`,
    `@variant\\s+(?:[a-z]+-)*(?:${STATE_NAMES}|${STATE_ATTRIBUTES})\\b`,
  ].join("|"),
);
// HTML controls, and the parts of Radix that render one. With asChild, the control
// is the child, which has its own states.
const CONTROL = new RegExp(
  "<(?:a|button|input|select|summary|textarea|" +
    "\\w+\\.(?:Action|Cancel|CheckboxItem|Close|Item|RadioItem|SubTrigger|Trigger)|" +
    "(?:Checkbox|Switch|Toggle)\\w*\\.Root)(?=[\\s/>])(?![^>]*\\sasChild\\b)",
);
const RAW_VALUE =
  /#[0-9a-f]{3,8}\b|\b(?:rgb|hsl|oklch|oklab|lab|lch)a?\(|\b\d*\.?\d+(?:px|rem|em)\b/i;

export function checkStructure(root) {
  const find = (pattern) =>
    globSync(pattern, { cwd: root, exclude: (name) => name.includes("node_modules") }).sort();
  const read = (file) => readFileSync(path.join(root, file), "utf8");
  // Not every "/*" opens a comment: accept="image/*" does not.
  const readCode = (file) =>
    read(file).replace(/(?<=^|[\s{}(),;])\/\*[\s\S]*?\*\/|(?<=^|\s)\/\/.*/g, "");
  const problems = [];

  const components = [
    ...find("packages/ui/src/components/**/*.tsx"),
    ...find("apps/*/src/**/{pages,components}/**/*.tsx"),
    ...find("packages/site/src/*.tsx"),
  ].filter((file) => !/\.(test|stories)\.tsx$/.test(file));

  for (const file of components) {
    const name = path.basename(file, ".tsx");
    if (!new RegExp(`export function ${name}\\b`).test(read(file))) {
      problems.push(`${file}: must export a component named ${name}`);
    }
  }

  for (const file of components.filter((name) => name.startsWith("packages/ui/"))) {
    const folder = path.basename(path.dirname(file));
    const story = path.join(path.dirname(file), `${folder}.stories.tsx`);
    const name = path.basename(file, ".tsx");
    if (!existsSync(path.join(root, story)) || !new RegExp(`\\b${name}\\b`).test(read(story))) {
      problems.push(`${file}: must be shown in ${story}`);
    }
  }

  const hasStates = (file) => /["'`\s]interactive["'`\s]/.test(readCode(file));
  // A component can take its classes from a file such as buttonVariants.ts.
  const importedStyles = (file) =>
    [...readCode(file).matchAll(/from\s+["'](\.[^"']+)["']/g)]
      .map(([, target]) => `${path.join(path.dirname(file), target)}.ts`)
      .filter((target) => existsSync(path.join(root, target)));

  const statesStory = find(STATES_STORY).map(readCode).join();
  for (const file of components.filter((name) => name.startsWith("packages/ui/"))) {
    const name = path.basename(file, ".tsx");
    if ([file, ...importedStyles(file)].some(hasStates)) {
      if (!new RegExp(`<${name}\\b`).test(statesStory)) {
        problems.push(`${file}: must be shown in every state in ${STATES_STORY}`);
      }
    } else if (CONTROL.test(readCode(file).replaceAll("=>", "="))) {
      problems.push(`${file}: a control must use the class interactive of ${STATES}`);
    }
  }

  for (const file of find("{apps,packages}/*/src/**/*.css").filter((name) => name !== STATES)) {
    if (STATE_SELECTOR.test(readCode(file))) {
      problems.push(`${file}: states are shared, use the class interactive of ${STATES}`);
    }
  }

  for (const file of find("apps/web/src/features/**/*.{ts,tsx}")) {
    const [, folder] = path.relative("apps/web/src/features", file).split(path.sep);
    if (!FEATURE_FOLDERS.includes(folder)) {
      problems.push(`${file}: must be in ${FEATURE_FOLDERS.join(", ")} of its feature`);
    }
  }

  for (const file of find("{apps,packages}/*/src/**/*.css").filter((name) => name !== TOKENS)) {
    read(file)
      .split("\n")
      .forEach((line, index) => {
        if (RAW_VALUE.test(line)) {
          problems.push(`${file}:${index + 1}: raw color or size, use a token of ${TOKENS}`);
        }
      });
  }

  return problems;
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const problems = checkStructure(process.cwd());
  problems.forEach((problem) => console.error(problem));
  process.exitCode = problems.length === 0 ? 0 : 1;
}
