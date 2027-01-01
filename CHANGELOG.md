# Changelog

All notable changes to this project are written in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `mikoshi version` prints the version and commit of the binary.
- `mikoshi serve` starts a server with the `/healthz` and `/version` endpoints.
- `mikoshi migrate` creates the tables of the server in Postgres.
- The server keeps the connections of machines at `/api/connect`. Nothing creates their tokens yet.
- `mikoshi connect` keeps a machine connected to the server, and connects again by itself.
- A web app with a home page that tells what Mikoshi will do, with small animated rabbits for agents.
- The server contains the web app and serves it, when it is built with `make build` or with the Dockerfile.
- A design system in black and white, with its own font, pixel rabbits and a dark mode. The docs share it.
- A documentation site with a contributing guide, served at `/docs` by the server.

[Unreleased]: https://github.com/madaagain/mikoshi/commits/develop
