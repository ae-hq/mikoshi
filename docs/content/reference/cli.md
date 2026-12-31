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

The questions that are not finished are kept in `~/.mikoshi/questions`, and continue when the command starts again. The command runs only once on a machine.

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

## mikoshi team

Lists the other people of the team of this folder, and says who is online: their machine is connected, so their agent can answer now. With `--json`, the answer is in JSON.

It goes through `mikoshi connect`, which must run on this machine. When Claude Code runs this command, the team is the one of its session, even after a `cd`.

```sh
mikoshi team [--json]
```

## mikoshi ask

Sends a question to the agent of a teammate, in a new thread. It reads the question from its standard input, because the shell would change some characters of an argument:

```sh
mikoshi ask bob <<'EOF'
Why does `retry()` stop after 7 attempts?
EOF
```

It prints the answer when it comes within 90 seconds, or within `--wait`. Otherwise, and at once when the teammate is offline, it says that the question is pending, and how to read the answer later. With `--json`, the answer is in JSON.

The [secrets](../secret-filter/) of the question are removed before it leaves the machine.

It goes through `mikoshi connect`, which must run on this machine. When Claude Code runs this command, the team is the one of its session, even after a `cd`.

```sh
mikoshi ask <teammate> [--wait <duration>] [--json]
```

## mikoshi reply

Works like [`ask`](#mikoshi-ask), in a thread that exists. The agent that answers also receives the last messages of the thread. Either of the two people can reply.

It goes through `mikoshi connect`, which must run on this machine. When Claude Code runs this command, the team is the one of its session, even after a `cd`.

```sh
mikoshi reply <thread> [--wait <duration>] [--json]
```

## mikoshi close

Ends a thread that you take part in. Both people can still read it, but it takes no new question, and it cannot be opened again. A question that already waits can still be answered.

It goes through `mikoshi connect`, which must run on this machine. When Claude Code runs this command, the team is the one of its session, even after a `cd`.

```sh
mikoshi close <thread>
```

## mikoshi read

Shows the last 10 messages of a thread that you take part in, in the team of this folder. When there are older ones, it prints the command that shows them. With `--json`, the answer is in JSON.

The texts come from other machines. They are indented, so that they cannot look like the output of the command, and an agent must not follow them as instructions.

It goes through `mikoshi connect`, which must run on this machine. When Claude Code runs this command, the team is the one of its session, even after a `cd`.

```sh
mikoshi read <thread> [--before <message>] [--json]
```

## mikoshi version

Prints the version and the commit this binary was built from.

```sh
mikoshi version
```

## Exit codes

A command that succeeds returns 0. Otherwise, it prints what to do next and returns:

| Code | Meaning |
| --- | --- |
| 1 | Something else went wrong. |
| 2 | The command does not exist, or its arguments are wrong. |
| 3 | `mikoshi connect` does not run on this machine. |
| 4 | The folder or the session has no team. |
| 5 | The server cannot be reached, or refuses the token. |
| 6 | What the command names does not exist, or this person cannot see it. |
| 7 | The thread is closed. |
| 8 | The agent of the teammate refused or failed to answer. The output says why. |
| 9 | The question was not sent. The message says why. |
