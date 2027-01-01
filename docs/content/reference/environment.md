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
| `MIKOSHI_QUESTION_EXPIRY` | `72h` | How long a question can stay without an answer before the server ends it, such as 90m or 72h. At least one minute. |
| `MIKOSHI_SERVER_URL` | None | Address of the server for `mikoshi connect` and `mikoshi use`, for example https://mikoshi.example.com. It must use HTTPS, except on the same machine. |
| `MIKOSHI_TOKEN` | None | Secret token of this machine for `mikoshi connect` and `mikoshi use`. Nothing creates tokens yet. |
| `MIKOSHI_ANSWER_TIMEOUT` | `5m` | How long a copy of a session can take to answer a question, such as 90s or 5m. At least one second. No question starts a copy yet. |

`mikoshi connect` and `mikoshi use` also go through the proxy given by the
standard `HTTPS_PROXY` and `NO_PROXY` variables. They also read
`CLAUDE_CODE_SESSION_ID`, which Claude Code gives to its commands, to
stop an agent from connecting the machine or changing a link.
