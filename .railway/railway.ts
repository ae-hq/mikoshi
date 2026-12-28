import { defineRailway, project, service } from "railway/iac";

// Applied by hand with "railway config apply". See docs/maintainers/railway.md.
export default defineRailway(() => {
  // No source on purpose. The CI uploads the code once every check of the
  // same commit passed, so Railway must never deploy from GitHub by itself.
  const mikoshi = service("mikoshi", {
    build: { builder: "DOCKERFILE", dockerfilePath: "Dockerfile" },
    healthcheck: "/healthz",
    healthcheckTimeout: 60,
  });

  return project("mikoshi", { resources: [mikoshi] });
});
