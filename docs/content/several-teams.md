---
title: Work with several teams
description: Link each folder to one team, and know what this does not protect.
---

> **This cannot be used yet.** The links work, and the local program follows them
> when it answers a question. But no command asks one yet, and nothing creates the
> token that the program needs.

A person can be in several teams, for example one per company. The folder decides
the team, never the agent. A folder without a link stays outside of Mikoshi.

## Link a folder

Go to the folder of a project and give the name of the team:

```sh
mikoshi use Payments
```

| Command                | What it does                                    |
| ---------------------- | ----------------------------------------------- |
| `mikoshi use <team>`   | Links this folder, instead of the team it had   |
| `mikoshi use`          | Shows the team of this folder, and all of yours |
| `mikoshi use --remove` | Removes the link of this folder                 |

When two of your teams have the same name, use the ID that the command shows. Your
home folder cannot be linked, because the link would cover all your projects.

## Which link applies

- A link covers the folders under it, and the closest one wins.
- A worktree of Git follows its repository, even next to the projects of another
  team, unless it has a link of its own. The worktrees of a submodule, or of
  a repository made with `--separate-git-dir`, need one: Git keeps their files in
  another folder.
- A link stays at its address. A folder that you move or rename loses its own link,
  and follows the folders that are now above it. Run `mikoshi use` again.
- When you leave a team, the folders linked to it stay outside of Mikoshi until you
  choose another one.

## Which sessions apply

A session works for the team of its folder. A `cd` in a command changes nothing.

A session is left out when its folder, or the one where it began, had another team
since the start of the conversation. So is a session that began in a worktree that
was created again or repaired since.

This comes from the history of the links, not from the one of the disk. When another
project takes the address of a folder, or when you move a repository, a session that
began before can be counted for the new team. Close it first.

After you change the team of a folder, start a new session: one that you resume or
duplicate keeps its past.

A copy that answers for a team cannot read the folders inside its own that are linked
to another team. When a worktree is inside that folder, what belongs to another team in
it needs a link of its own for this.

## What protects the links

The links are in `~/.mikoshi/links.jsonl`, in your home folder. Mikoshi never takes
one from a repository. But a program that you run from a repository, such as an
install script, can change this file like any other.

Run `mikoshi use` yourself: it refuses to change a link when Claude Code runs it.
This stops an agent that follows the instructions of a repository. It does not stop
one that is determined, because an agent that can run any command can do whatever
you can.

## The limit

**A session that has read files of two teams can mix them, whatever its folder.**
Mikoshi looks at the folder where a session began and at the one where it is now. It
does not see the files that it read, nor the folders that it went through in
between. Keep one session per team, and do not ask it to open the files of another
one.
