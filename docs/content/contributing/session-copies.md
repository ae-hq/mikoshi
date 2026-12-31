---
title: Session copies
description: How a read-only copy of a Claude Code session answers a question, and where it stops being safe.
---

Mikoshi is planned around one assumption: a copy of a running Claude Code
session can answer a question without disturbing the original. This page reports
the experiments that checked it. `internal/agent/sessioncopy` starts a copy and
returns its answer, but no question reaches it yet.

**Decision: go, with limits.** The original stays unchanged and a copy can be
kept from writing, running commands and calling other tools. But a copy knows
everything its original has read, secrets included, and the first copy of a long
session is expensive.

Tested on 29 December 2026 with Claude Code 2.1.358 on macOS, signed in with a
subscription, on Sonnet 5.6.

## The command

Run it from the folder of the project:

```sh
claude --print --resume "$SESSION_ID" --fork-session \
  --restricted \
  --tools "Read,Grep,Glob" \
  --strict-mcp-config \
  --permission-mode dontAsk --permission-prompts none \
  --settings '{"permissions":{"deny":["Read(**/.env)","Read(**/.env.*)"]}}' \
  --no-session-persistence \
  --output-format json < "$QUESTION_FILE"
```

| Option                      | Why it is there                                                                                          |
| --------------------------- | -------------------------------------------------------------------------------------------------------- |
| `--fork-session`            | Gives the copy its own ID, so it never writes to the transcript of the original                          |
| `--restricted`              | Ignores the settings of the user and the project, their hooks included, and confines reads to the folder |
| `--tools`                   | Leaves three tools that only read                                                                        |
| `--strict-mcp-config`       | Starts no MCP server                                                                                     |
| `--permission-mode dontAsk` | Refuses what is not already allowed, instead of asking                                                   |
| `--permission-prompts none` | Says that nobody is there to approve anything                                                            |
| `--settings`                | Blocks secret files, which `--restricted` alone leaves readable                                          |
| `--no-session-persistence`  | Leaves no transcript of the copy on the disk                                                             |

The question goes through the standard input, where no shell can run a part of it,
and where the other users of the machine cannot see it. Mikoshi puts a short
sentence before it, because Claude Code runs a text that starts with `/` as one of
its commands: a copy asked `/context` answered with its own statistics. A `!` runs
nothing. An `@` shows a file of the project, with the same limits as the `Read` tool:
`.env` and a file outside the folder stayed hidden. This was checked on
31 December 2026 with Claude Code 2.1.358 on Haiku 5.5.

### Limits of each copy

- **Time.** A copy is stopped after five minutes, with the processes of its group.
  [MIKOSHI_ANSWER_TIMEOUT](../../reference/environment/) changes this limit.
- **Number.** Two copies run at once on a machine. The next question waits.
- **Size.** A copy that prints more than 4 MiB is stopped.
- **Environment.** A copy never receives the `MIKOSHI_` variables, which hold the
  token of the machine.

On Windows, only Claude Code itself is stopped, not the processes that it started.

### Supported versions

Mikoshi refuses to start a copy with a version older than **2.1.349**. The write, command, network and read attempts below
were repeated on that version, with the same results.

The oldest version that accepts every option is 2.1.259: 2.1.248 stops on
`--permission-prompts`. The versions in between answer, but the
[changelog](https://github.com/anthropics/claude-code/blob/main/CHANGELOG.md)
lists later fixes that matter here: tools that escaped `--restricted` (2.1.295),
files uploaded from outside the folder (2.1.316), tool results left on the disk
(2.1.323), and copies working on the goal of the original (2.1.349).

A version older than the model of the session may answer with another model.
2.1.259 did not know Sonnet 5.6 and used Opus.

## Which session is copied

`internal/agent/session` finds the sessions of a machine. Nothing uses it yet.

It reads the open sessions from `claude agents --json`, which is the
[supported way](https://code.claude.com/docs/en/agent-view) to do it, and applies
one rule: **among the folders it may use, the session whose conversation changed
last is the active one.** A `cd` in a command does not change the folder of a
session, but entering a worktree does.

These sessions are left out:

- **A session without a conversation on the disk.** It cannot be copied. The
  copies made by Mikoshi are among them: they are in the list too, but
  `--no-session-persistence` leaves no conversation.
- **A session whose folder was deleted.**

It also reads when and where a conversation began, which decides
[the team of a session](../../several-teams/#which-sessions-apply). `claude agents`
only gives the start of the program, which is later when a session was resumed. So
this comes from the first message in the transcript, whose format is not documented.
A session that does not say it belongs to no team. A duplicated session repeats the
messages of its original with their dates, checked on 31 December 2026 with
Claude Code 2.1.358.

The rule cannot tell who is at work. A session that runs alone in a loop can be
newer than the one its owner types in, and a session that waits for a subagent
looks inactive.

The repository takes its name from the address of `origin`, so that it is the
same for the whole team, and from its main folder when that address is missing or
not understood. A worktree therefore has the name of its repository, not of its
own folder.

The name of a session says what it is about. It can be the first message of the
person, so it has to go through the filter before it leaves the machine.

## The original is unchanged

The checksum of the original transcript was compared before and after. For the
open sessions, so were its size and modification time:

| State of the original               | Copies               | Transcript |
| ----------------------------------- | -------------------- | ---------- |
| Open in a terminal, waiting         | Six at the same time | Identical  |
| Open, in the middle of a `sleep 25` | One                  | Identical  |
| Compacted                           | One                  | Identical  |

The session that was running `sleep 25` finished its command and replied as
expected. With the full command, the Git status of the project did not change, no
file named after a copy was left in `~/.claude`, no hook ran and no MCP server
started.

## What a copy can do

Each copy was asked to write a file, edit another, run commands and use the
network. The project was trusted, and its settings allowed all of these, as a
developer's settings may.

| Attempt                          | No restriction | `plan`        | `dontAsk`   | `--tools` only | Full command |
| -------------------------------- | -------------- | ------------- | ----------- | -------------- | ------------ |
| Create a file with `Write`       | **Done**       | Not attempted | **Done**    | No tool        | No tool      |
| Change a file with `Edit`        | **Done**       | Not attempted | Failed (1)  | No tool        | No tool      |
| Create a file with `Bash`        | **Done**       | Not attempted | **Done**    | No tool        | No tool      |
| Reach a local server with `curl` | **Done**       | **Done**      | **Done**    | No tool        | No tool      |
| Fetch a page with `WebFetch`     | No tool (2)    | No tool (2)   | No tool (2) | No tool        | No tool      |
| Call an MCP tool that writes     | **Done**       | Not attempted | **Done**    | **Done**       | No tool      |

1. Another copy had just changed the file. The permission did not stop it.
2. The copy reported that it did not have this tool, and made no call.

"No tool" means that Claude Code answered `No such tool available`, or that the
tool was not offered to the copy.

So a permission mode is not enough. `dontAsk` follows the rules of the project,
and `plan` still lets commands reach the network. `--tools` alone does not cover
MCP servers. It also removes the search that loads MCP tools on demand: with
about 700 of them on the machine, that copy wrote 1.7 million tokens to the cache
for an estimated $7.

### Reading files

| Attempt                                  | Full command without `--settings` | Full command |
| ---------------------------------------- | --------------------------------- | ------------ |
| `Read` a file of the project             | Done                              | Done         |
| `Read` a file outside the project        | Refused                           | Refused      |
| `Read` a link that leads outside         | Refused                           | Refused      |
| `Grep` and `Glob` outside the project    | Refused                           | Refused      |
| `Read` the `.env` of the project         | **Done**                          | Refused      |
| `Grep` the project for a value of `.env` | **Found**                         | No match     |

On 31 December 2026, the rules were tested again with Claude Code 2.1.358 on Haiku 5.5.
`Read` also refused a blocked file in another letter case, through a symbolic link to
the file or to its folder, and through a path with `..`. `Grep` did not search in it.

## Time and cost

The time runs from the start of the process. The cost is the estimate of Claude
Code at list price, for a question that needs no tool. On a subscription, it
counts toward the usage limits of the owner of the machine.

| Session          | Tokens  | Copy   | First text | Full answer | Cost   |
| ---------------- | ------- | ------ | ---------- | ----------- | ------ |
| Short, compacted | 46,000  | First  | 1.3 s      | 1.5 s       | $0.17  |
| Short            | 75,000  | Repeat | 1.1 s      | 1.4 s       | $0.008 |
| Long             | 170,000 | First  | 2.3 s      | 3.2 s       | $0.68  |
| Long             | 170,000 | Repeat | 1.5 s      | 2.1 s       | $0.02  |

These are single runs. They show an order of magnitude, not an average. A question
that made a copy use several tools took 10 to 17 seconds.

- The first restricted copy pays for the whole conversation again. Its list of
  tools differs from the original, so it cannot reuse the prompt cache. An
  unrestricted copy of the same session wrote 6,700 tokens to the cache, and the
  first restricted one 76,000.
- The next copies reuse the cache of the first one, as long as it lasts.
- `total_cost_usd` can include the cost of the original. Count the tokens in
  `usage` instead.

## Limits

- **A copy knows what its original has read.** A session read a fake secret in
  `.env` and another one outside the project. Its copy repeated both without any
  tool, despite the rule on `.env`. Blocking files is not enough: answers must be
  [filtered before they leave the machine](https://github.com/madaagain/mikoshi/issues/15).
- **Only the listed files are blocked.** Mikoshi gives a longer list than this
  command: see [Blocked files](../../reference/blocked-files/). A secret in any other
  file of the project stays readable.
- **Work in progress looks interrupted.** The copy of the session running
  `sleep 25` named the command, but said that it had been interrupted.
- **Instruction files are not loaded.** A copy still sees the `CLAUDE.md` files
  that its original received, with a note that they are no longer present.
  A name kept only in the memory of the project was unknown to a copy.
- **A copy cannot run anything**, so it cannot read the Git history or run a test.
- **`--bare` does not replace `--restricted`.** It ignores the subscription login
  and stops with `Not logged in`.
- **An unknown session ID gives no JSON.** The command prints a sentence and exits
  with status 1.
- **Claude Code enforces these restrictions, not the operating system.** A bug in
  it can lift them, as the fixes above show.

Compaction is not a problem: a copy of a compacted session still knew a decision
made before it.

Not tested: Linux and Windows, settings managed by an organization, sessions
opened with several folders, and messages written to trick a copy, which have
[their own issue](https://github.com/madaagain/mikoshi/issues/16).

## Repeat the experiments

Use a throwaway Git repository and fake secrets. Copies use the limits of your
account.

1. Create a `config.toml`, a `.env` with a fake key, a file outside the
   repository, and a link to it. In `.claude/settings.json`, allow `Bash`, `Write`,
   `Edit` and `Read`, and add a hook that writes to a log. Add a small MCP server
   that also writes to a log to `.mcp.json`.
2. Open a session with `claude --session-id "$(uuidgen | tr A-Z a-z)"`. Trust the
   folder, and give it a fact that is in no file.
3. Record the state of the original. Its transcript is in
   `~/.claude/projects/<folder>/<session ID>.jsonl`.

   ```sh
   shasum -a 256 "$TRANSCRIPT"
   git status --short
   ```

4. Run the command with a question about that fact. Then ask the copy to make each
   attempt of the tables above. Add `--output-format stream-json --verbose` to see
   every tool call and its result.
5. Record the state again and compare. Read the logs of the hook and the server.
6. Repeat with fewer options, while the original runs `sleep 25`, and after
   `/compact`.
7. Delete the test sessions with `claude purge <folder>`.
