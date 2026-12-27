---
title: Releasing
description: How code moves from develop to main.
sidebar:
  order: 1
---

`develop` maps to staging and `main` to production. A release is a pull request
from `develop` to `main`.

1. On a branch from `develop`, set the new version in `internal/version/VERSION`,
   and in `CHANGELOG.md` move the content of **Unreleased** under that version
   and today's date. Merge it into `develop`.
2. Open a pull request from `develop` to `main`, titled `chore(release): 1.2.3`.
   The CI refuses it if the changelog did not change.
3. Merge it with a merge commit, so that both branches keep the same history.
4. Follow the **CI** run on `main` until its last job, which compares the commit
   of the docs with the commit of the running app.

## What happens after a merge

Every push to `develop` or `main` runs the same steps, in this order:

1. All the checks run again, and the docs of that commit are built and checked.
2. The app is deployed. This step is disabled until
   [Railway is connected](../railway/).
3. The docs built in step 1 are published.
4. The commits of the online docs and of the running app are compared.

If a step fails, the next ones do not run. Broken docs therefore block the
deployment, and a failed deployment leaves the docs of the previous version
online.
