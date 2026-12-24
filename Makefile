BINARY     := marketplace
PKG        := github.com/miabi-io/marketplace
VERSION    ?= dev
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS    := -X $(PKG)/internal/buildinfo.Version=$(VERSION) -X $(PKG)/internal/buildinfo.CommitID=$(COMMIT) -X $(PKG)/internal/buildinfo.BuildDate=$(BUILD_DATE)
IMAGE      ?= ghcr.io/miabi-io/marketplace
PORT       ?= 8088

WEB_DIR       := web
EMBED_WEB_DIR := internal/web/dist

.PHONY: run serve generate lock lint lint-strict outdated freshness bump check-images e2e build build-ui build-all dev-ui test test-db vet check tidy docker help

run: ## Serve the API + storefront (MARKETPLACE_PORT to override :8088)
	MARKETPLACE_PORT=$(PORT) go run -ldflags "$(LDFLAGS)" ./cmd/marketplace server

serve: run ## Alias of run

generate: ## Rewrite export.json + registry/index.json (CI runs + diffs this)
	go run ./cmd/marketplace generate

lock: ## Write release.yaml (date + image digests) for new versions: make lock T="posta akili"
	go run ./cmd/marketplace lock $(T)

lint: ## Validate every embedded template (catalog drift check)
	go run ./cmd/marketplace lint

lint-strict: ## Lint and fail on warnings (missing README, release info, image locks)
	go run ./cmd/marketplace lint --strict

outdated: ## Report templates with newer upstream tags: make outdated [T="grafana"]
	go run ./cmd/marketplace outdated $(T)

freshness: ## Rewrite registry/freshness.json (the weekly CI report)
	go run ./cmd/marketplace outdated --write registry/freshness.json

bump: ## Publish new versions with newer tags: make bump T=grafana [ARGS="--major|--dry-run|--all|--set app=tag"]
	go run ./cmd/marketplace bump $(ARGS) $(T)

check-images: ## Verify every installable image resolves: make check-images [T=...] [ARGS=--strict]
	go run ./cmd/marketplace check-images $(ARGS) $(T)

e2e: ## Install/upgrade templates on a live Miabi (MIABI_E2E_URL/TOKEN/WORKSPACE): make e2e T=grafana [ARGS="--upgrade --insecure"]
	go run ./cmd/marketplace e2e $(ARGS) $(T)

build: ## Build the marketplace binary into bin/
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/marketplace

build-ui: ## Build the storefront (Vue) and stage it for embedding
	npm --prefix $(WEB_DIR) ci
	npm --prefix $(WEB_DIR) run build
	# Keep the committed .gitkeep so go build still works on a clean tree.
	rm -rf $(EMBED_WEB_DIR)
	cp -r $(WEB_DIR)/dist $(EMBED_WEB_DIR)
	touch $(EMBED_WEB_DIR)/.gitkeep

build-all: build-ui build ## Build the storefront and the server binary

dev-ui: ## Run the Vite dev server (proxies /v1 -> :8088)
	npm --prefix $(WEB_DIR) run dev

test: ## Run tests (the database ones skip; see test-db)
	go test ./...

TEST_PG_PORT ?= 55440
test-db: ## Run every test against a throwaway Postgres
	@docker rm -f marketplace-test-pg >/dev/null 2>&1 || true
	docker run -d --rm --name marketplace-test-pg -e POSTGRES_USER=marketplace -e POSTGRES_PASSWORD=marketplace \
		-p $(TEST_PG_PORT):5432 postgres:18-alpine >/dev/null
	@until docker exec marketplace-test-pg pg_isready -h 127.0.0.1 -U marketplace >/dev/null 2>&1; do sleep 0.5; done
	MARKETPLACE_TEST_DATABASE_URL="postgres://marketplace:marketplace@localhost:$(TEST_PG_PORT)/marketplace?sslmode=disable" \
		go test -count=1 ./... ; status=$$?; docker rm -f marketplace-test-pg >/dev/null; exit $$status

vet: ## Static analysis
	go vet ./...
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed, skipping"

check: vet test lint ## Full local CI: vet, test, and lint the catalog

tidy: ## Sync go.mod / go.sum
	go mod tidy

docker: ## Build the Docker image
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(IMAGE):$(VERSION) -t $(IMAGE):latest .

help: ## List targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
