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

## mikoshi connect

Keeps this machine connected to the server at `MIKOSHI_SERVER_URL` with its `MIKOSHI_TOKEN`, and stops cleanly on Ctrl+C or SIGTERM. It does not answer questions yet.

When the connection is lost, it connects again by itself, after a delay that grows from one second to one minute. It stops when the server refuses the token, or uses another version of the protocol.

```sh
mikoshi connect
```

## mikoshi version

Prints the version and the commit this binary was built from.

```sh
mikoshi version
```
