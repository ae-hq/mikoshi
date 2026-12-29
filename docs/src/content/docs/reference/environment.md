---
title: Environment variables
description: Every environment variable Mikoshi reads.
editUrl: false
---

<!-- Generated from internal/config by "make generate". Do not edit. -->

| Name | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | TCP port the server listens on. |
| `DATABASE_URL` | `postgres://mikoshi@localhost:5480/mikoshi` | Address of the Postgres database. The default is the one that `make db` starts. Only `mikoshi migrate` uses it for now. |
