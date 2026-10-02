.PHONY: help install dev build typecheck test vet verify test-e2e

help:
	@echo "Targets: install dev build typecheck test vet verify test-e2e"

install:
	cd web && yarn install --immutable
	cd api && go mod download

dev:
	cd web && yarn dev

build:
	cd web && yarn build
	cd api && go build -o server .

typecheck:
	cd web && yarn typecheck

test:
	cd web && yarn test
	cd api && go test ./...

vet:
	cd api && go vet ./...

verify:
	cd web && yarn verify

test-e2e:
	cd web && yarn test:e2e
