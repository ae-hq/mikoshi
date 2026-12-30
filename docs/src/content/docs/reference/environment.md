---
title: Environment variables
description: Every environment variable Mikoshi reads.
editUrl: false
---

<!-- Generated from internal/config by "make generate". Do not edit. -->

| Name | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | TCP port the server listens on. |
| `DATABASE_URL` | `postgres://mikoshi@localhost:5480/mikoshi` | Address of the Postgres database. The default is the one that `make db` starts. |
| `MIKOSHI_SERVER_URL` | None | Address of the server for `mikoshi connect`, for example https://mikoshi.example.com. It must use HTTPS, except on the same machine. |
| `MIKOSHI_TOKEN` | None | Secret token of this machine for `mikoshi connect`. Nothing creates tokens yet. |

`mikoshi connect` also goes through the proxy given by the standard `HTTPS_PROXY`
and `NO_PROXY` variables.
