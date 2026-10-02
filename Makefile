ROOT := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
DEV := python3 "$(ROOT)scripts/dev.py"
COMPOSE_DEV := docker compose --project-directory "$(ROOT)" -f "$(ROOT)compose.dev.yaml"
.DEFAULT_GOAL := help

.PHONY: help install dev build typecheck test vet verify test-e2e

help:
	@echo "Dev: make backend dev | make frontend dev | make backend kill | make frontend kill"
	@echo "Infra: make infra-up | make infra-down | make infra-status; stop both apps: make kill"
	@echo "Checks: install build typecheck test vet verify test-e2e"

install:
	cd "$(ROOT)web" && yarn install --immutable
	cd "$(ROOT)api" && go mod download

# Make treats space-separated words as separate goals; selectors consume the action.
.PHONY: backend frontend dev kill backend-dev frontend-dev backend-kill frontend-kill infra-up infra-down infra-status
ifneq ($(filter backend frontend,$(MAKECMDGOALS)),)
ifneq ($(words $(filter dev kill,$(MAKECMDGOALS))),1)
$(error Use make backend dev, make frontend dev, make backend kill, or make frontend kill)
endif
dev kill:
	@:
else
dev: frontend-dev
kill: backend-kill frontend-kill
endif

backend frontend:
	$(DEV) $@ $(filter dev kill,$(MAKECMDGOALS))

backend-dev:
	$(DEV) backend dev
frontend-dev:
	$(DEV) frontend dev
backend-kill:
	$(DEV) backend kill
frontend-kill:
	$(DEV) frontend kill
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
