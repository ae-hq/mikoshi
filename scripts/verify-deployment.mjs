// Waits until every given site serves the expected commit. Fails if one of them
// still serves another commit at the end, because the docs and the app differ.
//
// Usage: node scripts/verify-deployment.mjs <commit> <version url>...
import { setTimeout as sleep } from "node:timers/promises";
import { pathToFileURL } from "node:url";

const REQUEST_TIMEOUT_MS = 10_000;

export async function servedCommit(url) {
  try {
    const response = await fetch(`${url}?t=${Date.now()}`, {
      signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
    });
    if (!response.ok) return `HTTP ${response.status}`;
    const { commit } = await response.json();
    return commit;
  } catch (error) {
    return `unreachable (${error.message})`;
  }
}

export async function verify(commit, urls, { timeoutMs, intervalMs }) {
  const deadline = Date.now() + timeoutMs;
  for (;;) {
    const served = await Promise.all(urls.map(servedCommit));
    const problems = urls
      .map((url, index) => `${url}: expected ${commit}, got ${served[index]}`)
      .filter((_, index) => served[index] !== commit);
    if (problems.length === 0 || Date.now() >= deadline) return problems;
    await sleep(intervalMs);
  }
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [commit, ...urls] = process.argv.slice(2);
  if (!commit || urls.length === 0) throw new Error("Give a commit and at least one URL");
  const problems = await verify(commit, urls, { timeoutMs: 10 * 60_000, intervalMs: 10_000 });
  problems.forEach((problem) => console.error(problem));
  if (problems.length === 0) console.log(`${urls.join(" and ")} serve ${commit}`);
  process.exitCode = problems.length === 0 ? 0 : 1;
}
