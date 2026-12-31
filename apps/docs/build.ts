// What this build of the docs describes. Each server serves the docs of its own
// commit, so staging shows develop and production shows main.
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";

const versionFile = path.join(import.meta.dirname, "../../internal/version/VERSION");
export const version = readFileSync(versionFile, "utf8").trim();

export const commit =
  process.env.DOCS_COMMIT ??
  execFileSync("git", ["rev-parse", "HEAD"], { encoding: "utf8" }).trim();
