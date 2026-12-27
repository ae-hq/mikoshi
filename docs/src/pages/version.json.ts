import type { APIRoute } from "astro";

import { channel, commit, version } from "../../site.mjs";

// Read by scripts/verify-deployment.mjs to compare the docs with the running app.
export const GET: APIRoute = () => Response.json({ version, commit, channel });
