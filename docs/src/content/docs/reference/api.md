---
title: HTTP API
description: Every HTTP endpoint of the Mikoshi server.
editUrl: false
---

<!-- Generated from internal/server by "make generate". Do not edit. -->

## GET /healthz

Reports that the server is up. Used by the hosting platform.

Example response:

```json
{
  "status": "ok"
}
```

## GET /version

Returns the version and commit of the running server.

Example response:

```json
{
  "version": "1.2.3",
  "commit": "0123456789abcdef0123456789abcdef01234567"
}
```
