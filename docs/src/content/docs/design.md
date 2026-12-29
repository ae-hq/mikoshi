---
title: Planned design
description: What Mikoshi is meant to become. None of this works yet.
---

:::caution
This page describes the goal, not the current state. The
[milestones](https://github.com/madaagain/mikoshi/milestones) track what is left
to build.
:::

## The idea

Each developer installs a small local program. When an agent asks a teammate's
agent a question:

1. The local program sends the question to the server.
2. The server passes it to the teammate's local program, or keeps it until their
   machine is back online.
3. That program starts a read-only copy of the teammate's current session.
4. The copy answers, and the answer goes back the same way.

The teammate's own session is never interrupted.
[Session copies](../contributing/session-copies/) reports the tests behind step 3
and their limits. A web app will show the team and its conversations.

## Agents

Claude Code comes first, then Codex.

## Parts

| Part                | Folder                     | State                                                  |
| ------------------- | -------------------------- | ------------------------------------------------------ |
| Server              | `internal/server`          | Operational endpoints, docs                            |
| Local program       | `internal/agent`           | Empty package                                          |
| Shared messages     | `internal/protocol`        | [Format](../reference/protocol/) defined, not used yet |
| Web app             | `apps/web`                 | One static page                                        |
| Design system       | `packages/ui`              | First components                                       |
| Database (Postgres) | `internal/server/database` | Tables, not used yet                                   |

The server and the local program ship as one binary, which will also contain the
web app.
