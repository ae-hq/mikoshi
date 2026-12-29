import assert from "node:assert/strict";
import { createServer } from "node:http";
import { test } from "node:test";

import { verify } from "./verify-deployment.mjs";

const quick = { timeoutMs: 100, intervalMs: 5 };

async function serve(t, commits) {
  const server = createServer((_request, response) => {
    const commit = commits.length > 1 ? commits.shift() : commits[0];
    response.statusCode = commit === undefined ? 503 : 200;
    response.end(JSON.stringify({ commit }));
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => server.close());
  return `http://127.0.0.1:${server.address().port}/version`;
}

test("passes when the app and the docs serve the commit", async (t) => {
  const urls = [await serve(t, ["abc"]), await serve(t, ["abc"])];
  assert.deepEqual(await verify("abc", urls, quick), []);
});

test("waits for a deployment that is still starting", async (t) => {
  const url = await serve(t, [undefined, "old", "abc"]);
  assert.deepEqual(await verify("abc", [url], quick), []);
});

test("fails when the docs and the app differ", async (t) => {
  const urls = [await serve(t, ["abc"]), await serve(t, ["old"])];
  const problems = await verify("abc", urls, quick);
  assert.equal(problems.length, 1);
  assert.match(problems[0], /expected abc, got old/);
});

test("fails when a site is down", async (t) => {
  assert.match((await verify("abc", [await serve(t, [undefined])], quick))[0], /HTTP 503/);
});
