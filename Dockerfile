FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS sites
WORKDIR /src
COPY . .
RUN corepack enable && CI=true pnpm install --frozen-lockfile --filter "@mikoshi/web..." --filter "@mikoshi/docs..."
RUN pnpm --filter @mikoshi/web build
# "railway up" uploads files without the Git history, so the deployment writes
# the commit to a .commit file. A local build can pass --build-arg COMMIT.
ARG COMMIT=""
RUN DOCS_COMMIT="${COMMIT:-$(cat .commit 2>/dev/null || echo unknown)}" \
  pnpm --filter @mikoshi/docs build

FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY . .
COPY --from=sites /src/apps/web/dist internal/web/site
COPY --from=sites /src/apps/docs/dist internal/docs/site
ARG COMMIT=""
RUN commit="${COMMIT:-$(cat .commit 2>/dev/null || echo unknown)}" && \
  CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/madaagain/mikoshi/internal/version.commit=${commit}" \
    -o /mikoshi ./cmd/mikoshi

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /mikoshi /mikoshi
ENTRYPOINT ["/mikoshi"]
CMD ["serve"]
