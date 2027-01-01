# Railway setup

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

4. In each environment, open the service settings and generate a public domain,
   or add your own. The docs are at `/docs` on that domain.

5. In each environment, give these variables to the service. Without the public address,
   the server only listens to its own machine and the healthcheck fails.

   | Name                       | Value                                                           |
   | -------------------------- | --------------------------------------------------------------- |
   | `DATABASE_URL`             | The address of a Postgres database, version 18 or later         |
   | `MIKOSHI_PUBLIC_URL`       | The public address of this environment, which starts with https |
   | `MIKOSHI_EMAIL_FROM`       | The sender of the emails, on a domain verified in Resend        |
   | `RESEND_API_KEY`           | A Resend key that can only send emails                          |
   | `MIKOSHI_CLIENT_IP_HEADER` | `X-Real-IP`, where Railway writes the address of the visitor    |

6. Run `mikoshi migrate` with the same `DATABASE_URL` before the first deployment, and
   after each one that changes the tables.

Do not connect the service to the GitHub repository. Railway would then deploy
on every push, without waiting for the checks.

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
