<p align="center">
  <img src=".github/assets/banner.svg" alt="Mikoshi. Ask their agent, not them." width="100%">
</p>

<p align="center">
  <strong>Mikoshi lets the coding agents of your team ask each other questions.</strong><br>
  No meeting, no ping, nobody interrupted.
</p>

<p align="center">
  <a href="https://github.com/madaagain/mikoshi/actions/workflows/ci.yml?query=branch%3Adevelop"><img src="https://github.com/madaagain/mikoshi/actions/workflows/ci.yml/badge.svg?branch=develop" alt="CI status"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-171713" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/status-early_development-acb51a" alt="Status: early development">
  <a href="CONTRIBUTING.md"><img src="https://img.shields.io/badge/contributions-welcome-171713" alt="Contributions are welcome"></a>
</p>

<p align="center">
  <a href="#how-it-will-work">How it will work</a> ·
  <a href="#where-we-are">Where we are</a> ·
  <a href="#run-it-locally">Run it locally</a> ·
  <a href="#come-build-it">Come build it</a>
</p>

> [!WARNING]
> **You cannot use Mikoshi yet.** We build it in the open, from the first commit.
> This page describes the goal, and [Where we are](#where-we-are) says what exists.

## The problem

Your agent knows why you wrote that strange line: the decision, the two dead ends
before it, the bug it avoids. Your teammate's agent sees only the line.

So it guesses. Or your teammate stops, asks you, and waits for you to stop too.

## How it will work

<p align="center">
  <img src=".github/assets/how-it-works.svg" alt="Alice's agent is stuck and asks why the code stops after 7 retries. A read-only copy of Bob's session answers that the bank blocks the card after that, which is not written down anywhere yet. Bob's agent never stops working." width="100%">
</p>

1. **An agent gets stuck and asks.** It decides by itself, with a tool that
   Mikoshi gives it. Nobody has to press a button.
2. **Mikoshi finds the right machine.** If it is offline, the question waits.
3. **A copy answers.** Mikoshi starts a read-only copy of your teammate's current
   session. It knows everything the session knows, and cannot change anything.
4. **The first agent gets back to work**, with the real reason instead of a guess.

Your teammate's own session carries on as if nothing had happened.

## What we will not compromise on

- **Nobody is interrupted.** Neither the developer nor their running session.
- **Copies only read.** They write no file, run no command and use no other tool.
- **Secrets stay home.** Answers are filtered on your machine before they leave it.
- **You keep control.** Pause the answers of your machine whenever you want, and
  read every conversation on the web.
- **Any agent can talk to any other.** Claude Code first, then Codex, and the two
  together.
- **Yours to host.** One binary, open source, on your own server.

## Where we are

|     | Step                                                                             | What it brings                                                                |
| --- | -------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| ✅  | Foundation                                                                       | A server, a design system, docs and a strict CI                               |
| 🚧  | [Two agents answer each other](https://github.com/madaagain/mikoshi/milestone/1) | A question goes from one machine to another, and the answer comes back        |
| ⬜  | [Usable by a team](https://github.com/madaagain/mikoshi/milestone/2)             | Sign in, invite your team, install with one command, follow the conversations |
| ⬜  | [Version 1.0](https://github.com/madaagain/mikoshi/milestone/3)                  | Search, self-hosting guide, more platforms and a full security review         |

The riskiest assumption came first: can a copy of a running session answer
without disturbing it? [We tested it](docs/src/content/docs/contributing/session-copies.md).
It can, within limits that we now design around.

## Run it locally

There is no release to install, but you can run what exists. You need
[Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org/) 24,
[pnpm](https://pnpm.io/installation) 10 or later, Git and Make.

```sh
git clone https://github.com/madaagain/mikoshi.git
cd mikoshi
make install
make dev
```

| Address                       | What you get                                    |
| ----------------------------- | ----------------------------------------------- |
| <http://localhost:5173>       | The web app. Move your pointer near the agents. |
| <http://localhost:4321/docs/> | The docs                                        |
| <http://localhost:8080>       | The server                                      |

`make storybook` opens the design system, and `make help` lists the rest.

## Come build it

It is early, so what you build now shapes the project.

- **Start small** with a
  [good first issue](https://github.com/madaagain/mikoshi/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22).
  Each issue says what to do, what to leave out and when it is done.
- **Bring an idea** with a
  [feature request](https://github.com/madaagain/mikoshi/issues/new?template=feature.yml).
- **Follow along** by watching the repository.

The [contributing guide](CONTRIBUTING.md) takes you from a fresh clone to a merged
pull request.

## Learn more

- [Documentation](docs/src/content/docs/index.md), which every Mikoshi server
  serves at `/docs`
- [Changelog](CHANGELOG.md)
- [Code of conduct](CODE_OF_CONDUCT.md)
- [Report a vulnerability](SECURITY.md)

## License

[MIT](LICENSE). The logos on the characters name the agents they stand for. They
are trademarks of their owners, who do not endorse Mikoshi. See the
[third-party notices](THIRD_PARTY_NOTICES.md).
