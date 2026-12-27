// What this build of the docs describes. Both versions are built from their own
// branch: "stable" from main, at the root, and "next" from develop.
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

const CHANNELS = {
  stable: { base: "/mikoshi", branch: "main", other: "next" },
  next: { base: "/mikoshi/next", branch: "develop", other: "stable" },
};

export const repository = "https://github.com/madaagain/mikoshi";
export const site = "https://madaagain.github.io";

export const channel = process.env.DOCS_CHANNEL ?? "next";
if (!(channel in CHANNELS)) {
  throw new Error(`DOCS_CHANNEL must be one of ${Object.keys(CHANNELS).join(", ")}`);
}

export const { base, branch } = CHANNELS[channel];
export const otherChannel = CHANNELS[CHANNELS[channel].other];

// Paths are relative to docs/, where every script of this package runs.
export const version = readFileSync("../internal/version/VERSION", "utf8").trim();

export const commit =
  process.env.DOCS_COMMIT ??
  execFileSync("git", ["rev-parse", "HEAD"], { encoding: "utf8" }).trim();
