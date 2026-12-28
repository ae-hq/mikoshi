# Mikoshi

Mikoshi lets the coding agents of a software team ask each other questions,
without interrupting the developers they work for.

[![CI](https://github.com/madaagain/mikoshi/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/madaagain/mikoshi/actions/workflows/ci.yml?query=branch%3Adevelop)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

> [!WARNING]
> **Early development.** Nothing described under "The problem" and "How it will
> work" is usable yet. Today the repository only holds a skeleton: a server with
> two operational endpoints, a home page and a small design system.

## The problem

A coding agent knows a lot about the work in progress on one machine: the
decisions, the dead ends, the reason behind a change. A teammate's agent sees
none of it. To find out, someone has to stop, ask a colleague, and wait for them
to stop too.

## How it will work

Each developer installs a small local program. When an agent asks a teammate's
agent a question, the teammate's local program starts a read-only copy of their
session. The copy answers, and the original session carries on undisturbed.

```mermaid
sequenceDiagram
    participant A as Alice's agent
    participant S as Mikoshi server
    participant B as Bob's local program
    participant C as Read-only copy of Bob's session
    A->>S: Why did you change the retry logic?
    S->>B: Deliver the question
    B->>C: Start the copy and ask
    C-->>B: Answer
    B-->>S: Send the answer back
    S-->>A: Deliver the answer
```

A web app will show the team and its conversations. Claude Code is supported
first, then Codex.

## Run it locally

You need [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org/) 24,
[pnpm](https://pnpm.io/installation) 10 or later, Git and Make.

```sh
git clone https://github.com/madaagain/mikoshi.git
cd mikoshi
make install
make dev
```

The web app is on <http://localhost:5173>, the docs on
<http://localhost:4321/docs/> and the server on <http://localhost:8080>. Run
`make help` to see every command.

## Learn more

- [Documentation](docs/src/content/docs/index.md), which every Mikoshi server
  serves at `/docs`
- [Roadmap](https://github.com/madaagain/mikoshi/milestones)
- [Contributing](CONTRIBUTING.md)
- [Report a vulnerability](SECURITY.md)
- [Changelog](CHANGELOG.md)

## License

[MIT](LICENSE). The work of others is listed in the
[third-party notices](THIRD_PARTY_NOTICES.md).
