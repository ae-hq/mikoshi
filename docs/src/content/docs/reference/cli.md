---
title: CLI commands
description: Every command of the mikoshi binary.
editUrl: false
---

<!-- Generated from internal/cli by "make generate". Do not edit. -->

## mikoshi serve

Starts the HTTP server and stops cleanly on Ctrl+C or SIGTERM. It is configured with environment variables.

```sh
mikoshi serve
```

## mikoshi migrate

Creates or updates the tables in the Postgres database at `DATABASE_URL`, then stops. It is safe to run again.

```sh
mikoshi migrate
```

## mikoshi version

Prints the version and the commit this binary was built from.

```sh
mikoshi version
```
