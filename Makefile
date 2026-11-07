ROOT := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
DEV := python3 "$(ROOT)scripts/dev.py"
COMPOSE_DEV := docker compose --project-directory "$(ROOT)" -f "$(ROOT)compose.dev.yaml"
.DEFAULT_GOAL := help

.PHONY: help install dev build typecheck test vet verify test-e2e

help:
	@echo "All apps: make app (backend → frontend → admin; streaming logs; Ctrl+C stops apps)"
	@echo "Individual: make backend dev | make frontend dev | make admin dev"
	@echo "Initial admin credentials: make admin-setup (private .env; no app processes started)"
	@echo "Stop: make backend kill | make frontend kill | make admin kill | make kill"
	@echo "Infra: make infra-up | make infra-down | make infra-status"
	@echo "Checks: install build typecheck test vet verify test-e2e"

install:
	cd "$(ROOT)web" && yarn install --immutable
	cd "$(ROOT)admin" && yarn install --immutable
	cd "$(ROOT)api" && go mod download

# Make treats space-separated words as separate goals; selectors consume the action.
.PHONY: app app-kill admin-setup backend frontend admin dev kill backend-dev frontend-dev admin-dev backend-kill frontend-kill admin-kill infra-up infra-down infra-status
ifneq ($(filter backend frontend admin app,$(MAKECMDGOALS)),)
ifneq ($(words $(filter backend frontend admin app,$(MAKECMDGOALS))),1)
$(error Select one app, or use make app to run all apps)
endif
ifeq ($(filter app,$(MAKECMDGOALS)),)
ifneq ($(words $(filter dev kill,$(MAKECMDGOALS))),1)
$(error Use make backend|frontend|admin dev|kill, or make app)
endif
else
ifeq ($(words $(filter dev kill,$(MAKECMDGOALS))),2)
$(error Select either dev or kill)
endif
endif
dev kill:
	@:
else
dev: frontend-dev
kill:
	@$(DEV) app kill
	@$(DEV) admin kill
	@$(DEV) frontend kill
	@$(DEV) backend kill
endif

app:
	@$(DEV) app $(if $(filter kill,$(MAKECMDGOALS)),kill,dev)
app-kill:
	@$(DEV) app kill
admin-setup:
	@python3 "$(ROOT)admin/scripts/setup.py"

backend frontend admin:
	@$(DEV) $@ $(filter dev kill,$(MAKECMDGOALS))

backend-dev:
	$(DEV) backend dev
frontend-dev:
	$(DEV) frontend dev
admin-dev:
	$(DEV) admin dev
backend-kill:
	$(DEV) backend kill
frontend-kill:
	$(DEV) frontend kill
admin-kill:
	$(DEV) admin kill
infra-up:
	$(COMPOSE_DEV) up -d --wait
infra-down:
	$(COMPOSE_DEV) down
infra-status:
	$(COMPOSE_DEV) ps

build:
	cd "$(ROOT)web" && yarn build
	cd "$(ROOT)api" && go build -o server .

typecheck:
	cd "$(ROOT)web" && yarn typecheck

test:
	cd "$(ROOT)web" && yarn test
	cd "$(ROOT)api" && go test ./...

vet:
	cd "$(ROOT)api" && go vet ./...

verify:
	cd "$(ROOT)web" && yarn verify

test-e2e:
	cd "$(ROOT)web" && yarn test:e2e
