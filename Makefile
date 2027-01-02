# Every command runs from the root. The CI runs these same targets.

# Pinned here so that everyone and the CI use the same versions.
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
GITLEAKS := go run github.com/zricethezav/gitleaks/v8@v8.30.1
SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0
ACTIONLINT := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12

COMMIT := $(shell git rev-parse HEAD 2>/dev/null)
LDFLAGS := -X github.com/madaagain/mikoshi/internal/version.commit=$(COMMIT)

.PHONY: help
help: ## Show this help
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-16s %s\n", $$1, $$2 }' Makefile

.PHONY: install
install: ## Install the dependencies
	go mod download
	pnpm install --frozen-lockfile

##### Run #####

.PHONY: dev dev-server dev-web docs
dev: ## Run the server, the web app and the docs
	@$(MAKE) -j3 dev-server dev-web docs
dev-server:
	@set -a; if [ -f .env ]; then . ./.env; fi; exec go run ./cmd/mikoshi serve
dev-web:
	@set -a; if [ -f .env ]; then . ./.env; fi; exec pnpm --filter @mikoshi/web dev

.PHONY: db postgres
db: postgres ## Start Postgres and update its tables
	@set -a; if [ -f .env ]; then . ./.env; fi; go run ./cmd/mikoshi migrate
postgres:
	docker compose up --detach --wait

.PHONY: storybook
storybook: ## Browse the design system
	pnpm --filter @mikoshi/ui storybook

docs: ## Run the docs site only
	@pnpm --filter @mikoshi/docs dev

##### Change #####

.PHONY: generate
generate: ## Regenerate the files that come from the code
	$(SQLC) generate
	go run ./tools/docgen

.PHONY: fmt
fmt: ## Format everything
	$(GOLANGCI_LINT) fmt
	pnpm exec prettier --write .

##### Check #####

.PHONY: check
check: check-generated lint test build-go build-web build-docs security ## Run every check of the CI

GENERATED := .env.example docs/content/reference docs/content/contributing/index.md internal/server/database/store
.PHONY: check-generated
check-generated: generate ## Fail if a generated file is out of date
	@status=$$(git status --porcelain -- $(GENERATED)); \
	if [ -n "$$status" ]; then \
		echo "Generated files are out of date. Run \"make generate\" and commit:"; \
		echo "$$status"; git diff -- $(GENERATED); exit 1; \
	fi

.PHONY: lint lint-go lint-web lint-ci
lint: lint-go lint-web lint-ci ## Check format, style, types and dead code
lint-go:
	$(GOLANGCI_LINT) run
lint-web:
	pnpm exec prettier --check .
	pnpm exec eslint --max-warnings 0 .
	node scripts/check-frontend-structure.mjs
	pnpm exec knip
	pnpm exec jscpd apps packages
	pnpm exec tsc
	pnpm -r typecheck
lint-ci:
	$(ACTIONLINT)

.PHONY: test test-go test-web test-scripts
test: test-go test-web test-scripts ## Run every test
test-go: postgres
	go test -race ./...
test-web:
	pnpm --filter @mikoshi/ui --filter @mikoshi/web --filter @mikoshi/docs test
test-scripts:
	node --test "scripts/*.test.mjs"

.PHONY: build build-go build-web build-docs
build: build-web build-docs ## Build the web app, Storybook, the docs, and the binary with both sites inside
	find internal/web/site internal/docs/site -mindepth 1 ! -name .gitkeep -delete
	cp -R apps/web/dist/. internal/web/site/
	cp -R apps/docs/dist/. internal/docs/site/
	@$(MAKE) build-go
build-go:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/mikoshi ./cmd/mikoshi
build-web:
	pnpm --filter @mikoshi/ui --filter @mikoshi/web build
build-docs:
	pnpm --filter @mikoshi/docs build
	node scripts/check-docs-build.mjs apps/docs/dist /docs

.PHONY: security scan-secrets audit-go audit-web
security: scan-secrets audit-go audit-web ## Look for secrets and vulnerable dependencies
# Without HEAD, gitleaks reads every fetched branch, so any branch could block develop.
scan-secrets:
	$(GITLEAKS) git --no-banner --redact --verbose --log-opts="--full-history HEAD"
audit-go:
	$(GOVULNCHECK) ./...
audit-web:
	pnpm audit
