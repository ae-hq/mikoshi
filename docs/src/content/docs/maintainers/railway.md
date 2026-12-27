---
title: Railway setup
description: How to connect staging and production, and enable deployments.
sidebar:
  order: 2
---

The deployment steps are ready in the CI but disabled. Railway is a paid
service, so a maintainer has to create the project.

## Create the project

You need the [Railway CLI](https://docs.railway.com/cli).

1. Create an empty project named `mikoshi` on
   [railway.com](https://railway.com/new), and rename its environment to
   `production`.
2. In the project settings, add a second environment named `staging`.
3. From the root of the repository, after `make install`, create the service in
   both environments from `.railway/railway.ts`:

   ```sh
   railway login
   railway link --project mikoshi --environment staging
   railway config apply
   railway link --project mikoshi --environment production
   railway config apply
   ```

4. In each environment, open the service settings and generate a public domain.

Do not connect the service to the GitHub repository. Railway would then deploy
on every push, without waiting for the docs.

## Connect GitHub

In the repository settings on GitHub, under **Environments**, `staging` and
`production` already exist. Add to each one:

| Kind     | Name            | Value                                                     |
| -------- | --------------- | --------------------------------------------------------- |
| Secret   | `RAILWAY_TOKEN` | A Railway project token created for that environment      |
| Variable | `APP_URL`       | The public address, such as `https://example.railway.app` |

Create the tokens in the Railway project, under **Settings**, then **Tokens**.

## Enable deployments

Under **Secrets and variables**, then **Actions**, add the repository variable
`RAILWAY_ENABLED` with the value `true`. The next push to `develop` deploys
staging. To stop deploying, delete the variable.
