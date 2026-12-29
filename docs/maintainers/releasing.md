# Releasing

`develop` maps to staging and `main` to production. A release is a pull request
from `develop` to `main`.

1. On a branch from `develop`, set the new version in `internal/version/VERSION`,
   and in `CHANGELOG.md` move the content of **Unreleased** under that version
   and today's date. Merge it into `develop`.
2. Open a pull request from `develop` to `main`, titled `chore(release): 1.2.3`.
   The CI refuses it if the changelog did not change.
3. Merge it with a merge commit, so that both branches keep the same history.
4. Follow the **CI** run on `main` until its last job, which deploys production
   and checks the commit of the app and of its docs.

## What happens after a merge

Every push to `develop` or `main` runs the same steps, in this order:

1. All the checks run again. They build the docs, and start the image that
   contains the app and its docs.
2. The app is deployed. This step is disabled until
   [Railway is connected](railway.md).
3. The commits served at `/version` and `/docs/version.json` are compared with
   the one that was merged.

If a step fails, the next ones do not run. The docs are inside the app, so
broken docs block the deployment, and a failed deployment leaves the previous
version of both online.
