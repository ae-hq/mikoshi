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
- Git and Make

## Build and start

```sh
git clone https://github.com/madaagain/mikoshi.git
cd mikoshi
make install
make dev
```

`make dev` starts the server on <http://localhost:8080>, the web app on
<http://localhost:5173> and these docs on <http://localhost:5173/docs/>. Stop
them all with Ctrl+C.

To check that the server answers, run this in another terminal:

```sh
curl http://localhost:8080/version
```

## Configuration

The server is configured with [environment variables](../reference/environment/).
`make dev` reads them from a `.env` file at the root of the repository, if there
is one. Start from the example:

```sh
cp .env.example .env
```

## Build the binary

```sh
make build
./bin/mikoshi serve
```

The binary contains the docs, on <http://localhost:8080/docs/>. A binary built
with `go build` alone does not. The web app is not part of it yet.
