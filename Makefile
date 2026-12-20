# yari.run developer entry points. Every target prints what it does.
SHELL := /bin/bash
.DEFAULT_GOAL := help

COMPOSE ?= docker compose
# The official Python image the Python harnesses are installed with and take their interpreter
# from: the same Debian release as the agent base image, pinned by tag and digest. It can point at
# a registry mirror that serves the same digest.
AGENT_PYTHON_IMAGE ?= docker.io/library/python:3.12-slim-bookworm@sha256:632b142d1919e68b62ff253ce73cec78dc0ea7ae7809f096f50e36311ac3d0b2
# Extra docker run options for the step that installs the Python harnesses, for networks that need
# them (a proxy and its certificate, for example).
AGENT_STAGE_DOCKER_ARGS ?=
# Load .env when present (else .env.example, whose values are local-only `change-me` defaults) so local
# commands see the same configuration as the services.
ifneq (,$(wildcard .env))
include .env
export
else ifneq (,$(wildcard .env.example))
include .env.example
export
endif
# Provider keys are for the LiteLLM container only (docker compose reads .env itself).
# yari services started from make never see them.
unexport ANTHROPIC_API_KEY OPENAI_API_KEY

.PHONY: check hooks catalog-table service-binaries help setup up down migrate gen lint test build api broker worker mcp agent-image client desktop mobile

help: ## List targets
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-14s %s\n", $$1, $$2}'

setup: ## Create .env, download Go modules, install JS dependencies
	@echo ">> setup: creating .env if missing, downloading Go modules, installing pnpm workspace"
	@test -f .env || sed -e "s|^YARI_BROKER_API_TOKEN=.*|YARI_BROKER_API_TOKEN=$$(openssl rand -hex 32)|" \
		-e "s|^YARI_BROKER_WORKER_TOKEN=.*|YARI_BROKER_WORKER_TOKEN=$$(openssl rand -hex 32)|" \
		-e "s|^YARI_TERMINAL_SECRET=.*|YARI_TERMINAL_SECRET=$$(openssl rand -hex 32)|" .env.example > .env
	go mod download
	pnpm install

up: ## Start local infrastructure (Postgres, OpenBao for the broker) and wait until healthy
	@echo ">> up: starting Postgres and OpenBao (use 'docker compose --profile auth|agent up -d' for Zitadel or LiteLLM)"
	$(COMPOSE) up -d --wait postgres openbao

down: ## Stop all local infrastructure, all profiles (keeps data volumes)
	@echo ">> down: stopping local infrastructure"
	$(COMPOSE) --profile auth --profile agent down

migrate: ## Apply goose migrations, then River migrations
	@echo ">> migrate: goose up, then rivermigrate (as the owner role)"
	go run ./cmd/migrate

gen: ## Generate code from proto (Go + TypeScript) and SQL (sqlc)
	@echo ">> gen: buf generate, sqlc generate (installs the pnpm workspace first if the TypeScript plugin is missing)"
	@test -x packages/api-client/node_modules/.bin/protoc-gen-es || pnpm install
	go tool buf generate
	go tool sqlc generate

lint: ## Lint proto, Go, and the TypeScript workspace
	@echo ">> lint: buf lint, go vet, TypeScript lint and type check"
	go tool buf lint
	go vet ./...
	pnpm -r --if-present lint
	pnpm -r --if-present check

test: ## Run Go tests (DB tests need YARI_TEST_DATABASE_URL)
	@echo ">> test: go test ./... (set YARI_TEST_DATABASE_URL, YARI_TEST_DOCKER=1 to enable more)"
	go test ./...

check: ## Run the full quality gate (the project's CI, run locally before every push; needs make up)
	@echo ">> check: forbidden content, secret scan, Go, generated code, govulncheck, web, mobile, desktop"
	./scripts/check.sh

hooks: ## Run make check automatically before every git push
	@echo ">> hooks: git config core.hooksPath .githooks"
	git config core.hooksPath .githooks

build: ## Build Go binaries into ./bin and the client SPA
	@echo ">> build: Go binaries into ./bin, client static build"
	mkdir -p bin
	go build -o bin/ ./cmd/...
	pnpm --filter client build

api: ## Run the Connect API server
	@echo ">> api: listening on $${YARI_API_ADDR:-:8080}"
	go run ./cmd/api

broker: ## Run the credential broker (creates the local Transit key first)
	@echo ">> broker: credential broker on $${YARI_BROKER_ADDR:-:8095}"
	go run ./cmd/broker setup
	go run ./cmd/broker

worker: ## Run the River worker (plan applies, agent sessions)
	@echo ">> worker: River worker (plan applies, and agent sessions when LiteLLM is configured)"
	go run ./cmd/worker

mcp: ## Run the MCP server (talks only to the Connect API)
	@echo ">> mcp: MCP server on $${YARI_MCP_ADDR:-:8090}"
	go run ./cmd/mcp

catalog-table: ## Print the Provider Catalog as the Markdown table used in the README
	@go run ./internal/provider/catalog/catalogdoc

service-binaries: ## Cross-build the Go services for the compose images (bin/linux)
	@echo ">> service-binaries: linux binaries for the yari-mcp container"
	mkdir -p bin/linux
	GOOS=linux CGO_ENABLED=0 go build -trimpath -o bin/linux/mcp ./cmd/mcp
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o bin/linux/yari-term ./cmd/yari-term

agent-image: service-binaries ## Build the hardened agent sandbox image (yari-agent:dev) and the MCP image
	@echo ">> agent-image: staging the harnesses and yari-term, then building yari-agent:dev"
	rm -rf agent/image/build && mkdir -p agent/image/build/harnesses
	cp agent/image/harnesses/package.json agent/image/harnesses/package-lock.json agent/image/build/harnesses/
	cd agent/image/build/harnesses && npm ci --os=linux --cpu=x64 --libc=glibc --no-audit --no-fund
	@# Several harnesses link or copy their binary into their own package when they install, and some
	@# also pull variants for other C libraries. Drop those packages so the image holds each binary once.
	cd agent/image/build/harnesses/node_modules && rm -rf @kilocode/cli-linux-x64* @xai-official/grok-linux-x64 \
		@anthropic-ai/claude-code-linux-x64 opencode-linux-x64* @github/copilot-linuxmusl-x64
	@# The Python harnesses: one virtual environment each, installed from the committed requirement
	@# files with every hash checked, at the path they have in the image.
	mkdir -p agent/image/build/pyharnesses
	docker run --rm $(AGENT_STAGE_DOCKER_ARGS) -e PIP_DISABLE_PIP_VERSION_CHECK=1 -e PIP_NO_CACHE_DIR=1 \
		-v $(CURDIR)/agent/image/pyharnesses:/lock:ro -v $(CURDIR)/agent/image/build/pyharnesses:/opt/pyharnesses \
		$(AGENT_PYTHON_IMAGE) sh -euc 'for h in vibe openhands; do python3.12 -m venv /opt/pyharnesses/$$h; \
			/opt/pyharnesses/$$h/bin/pip install --quiet --require-hashes --no-deps -r /lock/$$h.txt; \
			/opt/pyharnesses/$$h/bin/pip check; done; chown -R $(shell id -u):$(shell id -g) /opt/pyharnesses'
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o agent/image/build/yari-term ./cmd/yari-term
	docker build -t yari-agent:dev $(if $(AGENT_BASE_IMAGE),--build-arg BASE_IMAGE=$(AGENT_BASE_IMAGE)) \
		--build-arg PYTHON_IMAGE=$(AGENT_PYTHON_IMAGE) agent/image
	$(COMPOSE) --profile agent build yari-mcp

client: ## Run the Svelte client dev server on :5173
	@echo ">> client: Vite dev server on http://localhost:5173"
	pnpm --filter client dev

desktop: ## Run the Tauri desktop shell in dev mode
	@echo ">> desktop: Tauri dev (needs Rust and Tauri system dependencies)"
	pnpm --filter desktop tauri dev

mobile: ## Build the client, sync it into the Capacitor Android project
	@echo ">> mobile: client build, then cap sync android"
	pnpm --filter client build
	pnpm --filter mobile exec cap sync android
