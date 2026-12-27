// Checks the front-end rules that ESLint cannot see, because they are about
// files rather than code.
import { existsSync, globSync, readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

const FEATURE_FOLDERS = ["pages", "components", "hooks", "api"];
const TOKENS = "packages/ui/src/tokens.css";
const RAW_VALUE =
  /#[0-9a-f]{3,8}\b|\b(?:rgb|hsl|oklch|oklab|lab|lch)a?\(|\b\d*\.?\d+(?:px|rem|em)\b/i;

export function checkStructure(root) {
  const find = (pattern) =>
    globSync(pattern, { cwd: root, exclude: (name) => name.includes("node_modules") }).sort();
  const read = (file) => readFileSync(path.join(root, file), "utf8");
  const problems = [];

  const components = [
    ...find("packages/ui/src/components/**/*.tsx"),
    ...find("apps/web/src/**/{pages,components}/**/*.tsx"),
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
