// Checks the rules a pull request must follow beyond its code. They are
// described in CONTRIBUTING.md.
import { execFileSync } from "node:child_process";
import { pathToFileURL } from "node:url";

const TITLE =
  /^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)(\([a-z0-9-]+\))?!?: \S.*/;
const REASON = /^docs not needed because:[ \t]*(\S.{9,})$/im;
const LABEL = "docs-not-needed";

const isDocs = (file) => file.startsWith("docs/src/content/");
const isTest = (file) => /(_test\.go|\.test\.tsx?)$/.test(file);
const isUserFacing = (file) =>
  /^(cmd|internal|apps\/web\/src)\/|^apps\/web\/index\.html$/.test(file) && !isTest(file);

/** Keeps what GitHub shows. A comment that is never closed hides the rest. */
function withoutComments(text) {
  const [start, ...rest] = text.split("<!--");
  return start + rest.map((part) => part.split("-->").slice(1).join("-->")).join("");
}

export function checkPolicy({ title, body, labels, base, head, isFork, files }) {
  const problems = [];

  if (!TITLE.test(title)) {
    problems.push("The title must follow Conventional Commits, for example: fix(web): show errors");
  }

  const userFacing = files.filter(isUserFacing);
  if (userFacing.length > 0 && !files.some(isDocs)) {
    const reason = REASON.exec(withoutComments(body));
    if (!labels.includes(LABEL)) {
      problems.push(
        `These files can change what users see, but docs/ was not updated:\n  ${userFacing.join("\n  ")}\n` +
          `  Update docs/, or ask a maintainer for the ${LABEL} label.`,
      );
    } else if (!reason) {
      problems.push(
        `The ${LABEL} label needs a reason. Add this line to the description:\n` +
          "  Docs not needed because: <at least ten characters>",
      );
    }
  }

  if (base === "main") {
    if (head !== "develop" || isFork) problems.push("Only develop can be merged into main.");
    if (!files.includes("CHANGELOG.md")) {
      problems.push("A pull request to main must update CHANGELOG.md.");
    }
  }

  return problems;
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const { PR_TITLE, PR_BODY, PR_LABELS, PR_BASE, PR_HEAD, PR_IS_FORK } = process.env;
  // GitHub checks out a merge commit whose first parent is the target branch.
  const files = execFileSync("git", ["diff", "--name-only", "--no-renames", "HEAD^1", "HEAD"], {
    encoding: "utf8",
  });
  const problems = checkPolicy({
    title: PR_TITLE,
    body: PR_BODY ?? "",
    labels: JSON.parse(PR_LABELS),
    base: PR_BASE,
    head: PR_HEAD,
    isFork: PR_IS_FORK === "true",
    files: files.split("\n").filter(Boolean),
  });
  problems.forEach((problem) => console.error(`- ${problem}`));
  process.exitCode = problems.length === 0 ? 0 : 1;
}
