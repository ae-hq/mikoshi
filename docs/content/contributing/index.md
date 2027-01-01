---
title: Contributing guide
description: From a fresh clone to a merged pull request.
editUrl: https://github.com/madaagain/mikoshi/edit/develop/CONTRIBUTING.md
---

<!-- Generated from CONTRIBUTING.md by "make generate". Do not edit. -->

Thank you for helping. This guide takes you from a fresh clone to a merged pull
request. By taking part, you agree to follow the
[code of conduct](https://github.com/madaagain/mikoshi/blob/develop/CODE_OF_CONDUCT.md).

## Set up the project

Install these first:

- [Go](https://go.dev/dl/) 1.27 or later
- [Node.js](https://nodejs.org/) 24 or later
- [pnpm](https://pnpm.io/installation) 10 or later. It switches by itself to the
  version pinned in `package.json`.
- [Docker](https://docs.docker.com/get-started/get-docker/), which runs Postgres
  for the database and its tests
- Git and Make. On Windows, use [WSL](https://learn.microsoft.com/windows/wsl/).

If you do not have write access, fork the repository on GitHub and clone your
fork instead of the URL below.

```sh
git clone https://github.com/madaagain/mikoshi.git
cd mikoshi
make install
make dev
```

The server runs on <http://localhost:8080>, the web app on
<http://localhost:5173> and the docs on <http://localhost:4321/docs/>.
`make storybook` opens the design system on <http://localhost:6006>. The server
starts without its database, but then no machine can connect. `make db` starts
Postgres on port 5480 and creates its tables.

## Find your way around

| Folder              | Content                                       |
| ------------------- | --------------------------------------------- |
| `cmd/mikoshi`       | Entry point of the binary                     |
| `internal/server`   | HTTP server, and the database in `database`   |
| `internal/agent`    | Local program that runs on each machine       |
| `internal/protocol` | Messages that the two exchange                |
| `internal/cli`      | Commands of the binary                        |
| `internal/config`   | Environment variables                         |
| `apps/web`          | Web app, organized by feature                 |
| `packages/ui`       | Design system                                 |
| `packages/site`     | What the web app and the docs share           |
| `docs`              | Text of the docs, and guides for maintainers  |
| `apps/docs`         | Site that shows the docs                      |
| `internal/web`      | Serves the web app                            |
| `internal/docs`     | Serves the documentation site at `/docs`      |
| `internal/site`     | What these two share                          |
| `scripts`, `tools`  | Checks used by the CI, and the docs generator |

## Pick an issue or propose an idea

- For a first contribution, choose a
  [good first issue](https://github.com/madaagain/mikoshi/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22).
  Check that the issues it depends on are closed, and leave a comment so that
  nobody else starts on it.
- For a new idea, open a
  [feature request](https://github.com/madaagain/mikoshi/issues/new?template=feature.yml)
  before writing code, so that we can agree on the approach first.
- For a typo or a small fix, open the pull request directly.

## Create a branch

`develop` is the default branch and maps to staging. `main` maps to production.
Both are protected, so every change goes through a pull request.

Start from `develop` and name the branch `type/short-description`, with one of
the types listed below:

```sh
git switch develop
git pull
git switch -c fix/reconnect-delay
```

Only maintainers merge `develop` into `main`, to
[make a release](https://github.com/madaagain/mikoshi/blob/develop/docs/maintainers/releasing.md).

## Write commits

The title of a pull request becomes its commit on `develop`, so it must follow
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). The CI
checks it. Commits inside the branch are squashed and can have any message.

```text
type(optional scope): what the change does
```

| Type       | Use it for                            |
| ---------- | ------------------------------------- |
| `feat`     | A new capability                      |
| `fix`      | A bug fix                             |
| `docs`     | Documentation only                    |
| `refactor` | A change that keeps the behavior      |
| `perf`     | A faster or lighter implementation    |
| `test`     | Tests only                            |
| `build`    | Build system or packaging             |
| `ci`       | CI workflows                          |
| `style`    | Formatting only                       |
| `chore`    | Everything else, such as dependencies |
| `revert`   | Undoing an earlier change             |

Add `!` before the colon for a breaking change, as in `feat(cli)!: rename serve`.

## Run the checks

`make check` runs the checks of the CI, except the ones listed under it. It
takes a few minutes the first time, because it downloads and builds the tools.
`make -j4 check` runs them in parallel.

| Command                | What it checks                                                      |
| ---------------------- | ------------------------------------------------------------------- |
| `make check-generated` | The files generated from the code are up to date                    |
| `make lint-go`         | Go format, golangci-lint, and gosec for security                    |
| `make lint-web`        | Format, ESLint, file structure, dead and duplicated code, types     |
| `make lint-ci`         | The workflow files                                                  |
| `make test-go`         | Go tests, with the race detector, on a real Postgres                |
| `make test-web`        | Web, docs and design system tests, and accessibility of the stories |
| `make test-scripts`    | Tests of the checks themselves                                      |
| `make build`           | The binary, the web app, Storybook, and the docs with their links   |
| `make scan-secrets`    | Secrets in the history of the current branch, with gitleaks         |
| `make audit-go`        | Known vulnerabilities in Go code, with govulncheck                  |
| `make audit-web`       | Known vulnerabilities in npm packages                               |

The CI also builds and starts the Docker image, runs CodeQL, and checks the
title, docs and changelog of the pull request.

`make fmt` fixes the format. Never disable a check to get a green CI. If a check
is wrong, say so in the pull request.

## Follow the front-end rules

The CI enforces most of them:

- Pages only assemble components. They hold no HTML tags of their own.
- One component per file, named like the file and written as
  `function Name() {}`.
- `apps/web/src/features/<feature>` only holds `pages`, `components`, `hooks` and
  `api`, and never imports from another feature.
- Network calls live in the `api` folder. Components get their data from hooks.
- Components of `packages/ui` make no network call, hold no text, and appear in
  Storybook.
- No inline style and no hardcoded color or size. Every value is a token of
  `packages/ui/src/tokens.css`.
- No `any`, no dead code, no duplicated code.

Reviewers check the rest, because no tool can:

- An existing component does not already do the job.
- A generic component is in `packages/ui`, and a component used by one feature
  stays in that feature.
- Component names are clear.
- Hooks hold the logic, and generic components hold no business logic.
- An abstraction has at least two real uses.
- The interface works with a keyboard, and its contrast is good in both themes.
  The Accessibility tab of Storybook helps.

To add a design system component, start from its
[shadcn/ui](https://ui.shadcn.com/docs/components) version, split it into one
file per component, and replace its colors and sizes with our tokens.

## Update the docs

Docs live in `docs/content` and change in the same pull request as the
code. The CI fails if a change in `cmd`, `internal` or `apps/web/src` comes
without one in the docs. Tests do not count.

- Commands, endpoints, environment variables and messages are documented from the
  code. Edit `internal/cli`, `internal/server`, `internal/config` or
  `internal/protocol`, run `make generate`, and commit the result.
- The database is described in SQL, in `internal/server/database`. Add a migration
  instead of changing one that is on `develop`, write its rollback, and run
  `make generate` to turn the queries into Go code.
- This guide is also a page of the docs. After editing `CONTRIBUTING.md`, run
  `make generate` too.
- Write every other page by hand, in Markdown. Describe only what works today. A
  new page goes in the list of `apps/docs/src/content.ts`.
- If users cannot see any difference, say why in the pull request, on the line
  `Docs not needed because:`. A maintainer then adds the `docs-not-needed` label.

Changes worth telling users about also go in `CHANGELOG.md`, under
**Unreleased**.

## Open the pull request

Push your branch and open a pull request to `develop`. A good one:

- does one thing, and stays small enough to review in one sitting
- explains what changes and why, and links its issue with `Closes #123`
- includes tests for the new behavior
- shows screenshots in light and dark mode when the interface changes

Open it as a draft if you want early feedback.

A maintainer reviews it once the CI passes. They may ask for changes: push new
commits to the same branch, without rewriting the ones already reviewed. When
everything is settled, the maintainer squashes and merges it into `develop`.

Found a vulnerability? Do not open an issue or a pull request. Follow the
[security policy](https://github.com/madaagain/mikoshi/blob/develop/SECURITY.md).
