# Mikoshi

Lets the agents of a team ask each other questions. Go server and local program
in one binary, React web app. Early development: read
`docs/content/design.md` for the goal and the issues for the plan.

## Commands

Run from the root. `make help` lists them all.

- `make install`: install the dependencies
- `make dev`: run the server (8080), the web app (5173) and the docs (4321)
- `make storybook`: browse the design system
- `make generate`: regenerate the reference docs and `.env.example`
- `make fmt`: format everything
- `make check`: run every check of the CI. `make -j4 check` is faster.

## Structure

- `cmd/mikoshi`: entry point of the binary
- `internal/server`, `internal/agent`, `internal/protocol`: server, local
  program, and the messages they share
- `internal/cli`, `internal/config`, `internal/version`: commands, environment
  variables, version
- `apps/web`: web app, which `internal/web` serves. `packages/ui`: design
  system. `packages/site`: what the web app and the docs share.
- `docs/content`: text of the docs, in Markdown. `apps/docs`: the site that shows
  it, which `internal/docs` serves at `/docs`. A new page goes in the list of
  `apps/docs/src/content.ts`.

## Branches

- Start from `develop` and open a pull request to `develop`. Never push to
  `develop` or `main`.
- A release is a pull request from `develop` to `main` that updates
  `CHANGELOG.md`.
- Name branches `type/short-description`. Pull request titles follow
  Conventional Commits.

## Docs

- A change that users can see updates `docs/` in the same pull request.
- Commands, endpoints, environment variables and messages are declared in
  `internal/cli`, `internal/server`, `internal/config` and `internal/protocol`.
  Run `make generate` after changing them, or after changing `CONTRIBUTING.md`,
  which is also a page of the docs. Never edit the generated files.
- Never describe a planned feature as if it existed.

## Front-end

- Pages only assemble components. Never define a component in a page file.
- One component per file, named like the file, declared as a function.
- A component used by one feature stays in that feature. A generic one goes to
  `packages/ui`, with a story. Check that it does not exist first.
- Generic components know nothing about the product: no API call, no business
  logic, no hardcoded text.
- Data fetching and logic live in hooks, not in display components.
- No hardcoded color or size, inline style, `any`, dead code or duplicated code.
  Every value comes from `packages/ui/src/tokens.css`.
- `apps/web/src/features/<feature>` holds `pages`, `components`, `hooks` and
  `api`. A feature never imports from another feature.
- No abstraction before it has two real uses.
- Follow the look described in `docs/content/contributing/design-system.md`, and
  check new components in both modes in the Overview story.

## Rules

- Everything in the repository is in English.
- Never disable a check to make the CI pass.
- Never commit a secret.
