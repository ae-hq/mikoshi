// What this build of the docs describes. Each server serves the docs of its own
// commit, so staging shows develop and production shows main.
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

export const repository = "https://github.com/madaagain/mikoshi";

// The path internal/docs serves the site under.
export const base = "/docs";

// Paths are relative to docs/, where every script of this package runs.
export const version = readFileSync("../internal/version/VERSION", "utf8").trim();

export const commit =
  process.env.DOCS_COMMIT ??
  execFileSync("git", ["rev-parse", "HEAD"], { encoding: "utf8" }).trim();
