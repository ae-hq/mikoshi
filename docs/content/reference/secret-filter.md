---
title: Secret filter
description: What the filter removes from a message, and what it cannot catch.
editUrl: false
---

<!-- Generated from internal/agent/privacy by "make generate". Do not edit. -->

A session knows everything it has read, secrets included, and its copy can repeat
them. The filter replaces the secrets of a text with `[secret removed]`. It runs on the
machine, before the text leaves it. Nothing sends questions or answers yet.

When the filter fails, for example because a blocked file is too large to be read, the
text is not sent at all.

## Known forms

These are removed wherever they come from:

- Private keys
- AGE keys
- AWS
- GitHub
- GitLab
- Google
- OpenAI, Anthropic and compatible services
- Groq, xAI, Perplexity, Replicate and Hugging Face
- Stripe
- Slack
- Discord
- Telegram
- Twilio
- SendGrid
- Resend
- npm, PyPI and Docker Hub
- Supabase
- DigitalOcean, Databricks, Grafana, Tailscale and Vault
- Shopify, Linear, Figma, Notion, Postman and Sentry
- JSON Web Tokens
- `Authorization` headers
- Passwords in an address
- Values next to a name such as `password`, `secret`, `token` or `api_key`

Commit hashes and UUIDs stay, except right after a name such as `token:`.

## Values of the blocked files

The filter also reads the [blocked files](../blocked-files/) of the project, on the
machine, each time it cleans a text. The project is the Git repository, or the
worktree, that holds the folder of the session. It removes:

- the values that follow a name such as `password`, `secret`, `token` or `key`;
- the passwords in an address;
- the long values that mix letters and digits, whatever their name;
- the same values, once written for an address, for XML or for JSON.

Ordinary settings stay in the messages, such as `production`, `3000` or `oauth2`. So
do commit hashes and the names of branches.

The filter does not read `node_modules`, the virtual environments of Python, the folders
that a link leads to, binary files, and the files that Mikoshi has no permission to
read. It fails in a project of more than 500,000 files, when the blocked files hold
more than 32 MiB of text, and for a session in the home folder.

## What it cannot catch

The filter lowers the risk, and cannot remove it. It misses:

- **a password that is an ordinary word**, such as `postgres`, or that has less than 6
  characters;
- **a value that was changed**: cut in pieces, translated, spelled or encoded, for
  example in Base64;
- **a secret without a known form** that comes from anywhere else than a blocked file
  of the project, such as another folder, an old version of the file, or a database;
- **private information that is not a secret**, such as a name or a contract.

It can also remove a text that only looks like a secret. The safest secret is the one
that no session ever reads.

## Why our own list

The rules of gitleaks were tried as a library on 31 December 2026, with 23 fake
secrets. They know more services, but they are made for code: they missed 8 of them,
such as a password in an address, an `Authorization` header, `DB_PASSWORD=` with a
short password, and a private key without its end. They would also add about 60
modules to the program that people run on their machine, which has 10. A short list
is easier to check, and the values of the blocked files do not depend on any list.
