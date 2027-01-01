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

Keeps this machine connected to the server at `MIKOSHI_SERVER_URL` with its `MIKOSHI_TOKEN`, and stops cleanly on Ctrl+C or SIGTERM, or when its terminal is closed.

While it runs, it answers the questions of your teammates with a read-only copy of your last active Claude Code session, among the ones that work for the team of the question. Without such a session, it refuses the question. `mikoshi use` says which folder works for which team. The copies use the limits of your Claude Code account.

The questions that are not finished are kept in `~/.mikoshi/questions`, and continue when the command starts again. With the same token, the command runs only once on a machine.

When the connection is lost, it connects again by itself, after a delay that grows from one second to one minute. It stops when the server refuses the token, or uses another version of the protocol.

Run it yourself: it refuses to start when Claude Code runs it, because the settings of a repository could send the token to another server.

```sh
mikoshi connect
```

## mikoshi use

Links the current folder to one of your teams, given by its name or its ID. The link covers the folders under it and the Git worktrees of the repository, and the closest link wins. Without a team, it shows the link of the folder and your teams. With `--remove`, it removes the link.

It reads your teams from the server at `MIKOSHI_SERVER_URL`, with your `MIKOSHI_TOKEN`. It refuses to change a link when Claude Code runs it, so run it yourself. [Work with several teams](../../several-teams/) explains the rules.

```sh
mikoshi use [<team> | --remove]
```

## mikoshi version

Prints the version and the commit this binary was built from.

```sh
mikoshi version
```
