COMPOSE := docker compose -f infra/local/compose/compose.yaml
GO_MODULES := platform/libs/go apps/auth-service apps/logger-sidecar
export AUTH_DATABASE_URL ?= postgres://auth:local-only@127.0.0.1:55432/auth?sslmode=disable
export REDIS_URL ?= redis://127.0.0.1:56379/0
export AMQP_URL ?= amqp://ds:local-only@127.0.0.1:56672
export NOTIFICATION_DATABASE_URL ?= mysql://notification:local-only@127.0.0.1:53306/notification
export KAFKA_BROKERS ?= 127.0.0.1:59092
export WEB_URL ?= http://localhost:3000

.PHONY: help tools install deps-up deps-down observability check-redaction migrate contracts contracts-check lint test test-integration \
	test-integration-go test-integration-ts test-e2e test-e2e-cluster drills dev \
	cloud cloud-plan manifests check-policies cluster aws-access release cluster-down

help: ## List targets
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "%-18s %s\n", $$1, $$2}'

tools: ## Install command-line tools
	brew bundle

install: ## Install dependencies and git hooks
	pnpm install
	lefthook install

deps-up: ## Start local data stores
	$(COMPOSE) up -d --wait

deps-down: ## Stop local data stores and telemetry backends
	$(COMPOSE) --profile observability down

observability: ## Start the local Collector (:54318) and Jaeger (http://localhost:56686)
	$(COMPOSE) --profile observability up -d --wait otel-collector jaeger

check-redaction: observability ## Send secrets to the local Collector and check that Jaeger gets none
	scripts/check-redaction.sh

migrate: ## Apply the services' database migrations
	dbmate --url "$(AUTH_DATABASE_URL)" --migrations-dir apps/auth-service/migrations --no-dump-schema up
	dbmate --url "$(NOTIFICATION_DATABASE_URL)" --migrations-dir apps/notification-service/migrations --no-dump-schema up

contracts: ## Lint contracts and regenerate code
	cd platform/contracts/proto && buf lint && buf generate

contracts-check: contracts ## Fail when generated code is stale
	git diff --exit-code -- platform/libs

lint: ## Lint everything
	scripts/check-file-length.sh
	pnpm lint
	pnpm typecheck
	@for m in $(GO_MODULES); do (cd $$m && golangci-lint run ./...) || exit 1; done

test: ## Run unit tests
	pnpm test
	@for m in $(GO_MODULES); do (cd $$m && go test -race ./...) || exit 1; done

# Suites run at once, except notification-service: it consumes the queue auth-service's tests read.
test-integration: deps-up migrate ## Run tests against real data stores
	@$(MAKE) --no-print-directory -j2 test-integration-go test-integration-ts
	pnpm --filter notification-service run test:integration

test-integration-go:
	@for m in $(GO_MODULES); do (cd $$m && go test -race -count=1 -tags=integration ./...) || exit 1; done

test-integration-ts:
	pnpm --filter @ds/messaging run test:integration
	pnpm --filter @ds/events run test:integration

test-e2e: ## Run the web app's browser tests against a fake gateway
	pnpm --filter webapp test:e2e

test-e2e-cluster: ## Follow one person through the deployed system, in a browser
	cd apps/webapp && pnpm exec playwright test -c playwright.cluster.config.ts

drills: ## Break one dependency at a time and check that no sign-up is lost
	scripts/drills/run.sh

dev: deps-up migrate ## Run the services and the web app on this machine
	scripts/dev.sh

cloud: ## Recreate the AWS emulator and apply Terraform to it (run by the user)
	infra/local/generate-secrets.sh
	infra/local/aws-emulator/run.sh
	terragrunt run --all --non-interactive --working-dir infra/live/local apply

cloud-plan: ## Plan the emulated AWS resources
	terragrunt run --all --non-interactive --working-dir infra/live/local plan

manifests: ## Render and validate charts and manifests offline
	scripts/check-manifests.sh

check-policies: ## Try allowed and forbidden connections inside the cluster
	scripts/check-policies.sh

cluster: ## Create the local cluster and deploy everything (run by the user, after cloud)
	infra/local/cluster/kind.sh
	infra/local/cluster/gitea.sh
	infra/local/cluster/aws-access.sh
	scripts/release.sh
	infra/local/cluster/argocd.sh

aws-access: ## Give the cluster the emulator's new credentials (run by the user, after each cloud)
	infra/local/cluster/aws-access.sh

release: ## Build images, load them into kind and push the new tags to local Gitea
	scripts/release.sh

cluster-down: ## Delete the local cluster and Gitea (run by the user)
	infra/local/cluster/down.sh
