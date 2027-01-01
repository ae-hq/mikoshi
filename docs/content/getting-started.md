---
title: Run from source
description: Build and start Mikoshi from its source code.
---

There is no release to download yet, so running Mikoshi means building it.

## Requirements

- [Go](https://go.dev/dl/) 1.27 or later
- [Node.js](https://nodejs.org/) 24 or later
- [pnpm](https://pnpm.io/installation) 10 or later, which then switches to the
  version pinned by the project
- [Docker](https://docs.docker.com/get-started/get-docker/), only for the database
- Git and Make

## Build and start

```sh
git clone https://github.com/madaagain/mikoshi.git
cd mikoshi
make install
make dev
```

`make dev` starts the server on <http://localhost:8080>, the web app on
<http://localhost:5173> and these docs on <http://localhost:4321/docs/>. Stop
them all with Ctrl+C.

To check that the server answers, run this in another terminal:

```sh
curl http://localhost:8080/version
```

## Configuration

Mikoshi is configured with [environment variables](../reference/environment/).
`make dev` and `make db` read them from a `.env` file at the root of the
repository, if there is one. The `mikoshi` binary itself does not read this file.
Start from the example:

```sh
cp .env.example .env
```

## Create the database

The server starts without its database, but it needs one to sign you in. To start
Postgres with Docker and create the tables:

```sh
make db
```

It listens on port 5480 of your machine only. For a Postgres of your own, version
18 or later, set `DATABASE_URL` and run `mikoshi migrate`.

Then [sign in](../sign-in/) on <http://localhost:5173/sign-in>. On your machine, the
server sends no email: the code is in its logs, in the terminal of `make dev`.

## Build the binary

```sh
make build
./bin/mikoshi serve
```

The binary contains the web app, on <http://localhost:8080>, and the docs, on
<http://localhost:8080/docs/>. A binary built with `go build` alone has neither.
