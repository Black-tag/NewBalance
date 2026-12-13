# NewBalance load balancer — Makefile stubs (targets wired in Week 1–2).

CONFIG ?= configs/example.yaml

.PHONY: run test integration demo-up demo-down help

help:
	@echo "Targets:"
	@echo "  make run          — go run ./cmd/lb -config $(CONFIG)"
	@echo "  make test         — go test ./..."
	@echo "  make integration  — go test -tags=integration ./test/integration/..."
	@echo "  make demo-up      — docker compose -f deploy/docker-compose.yml up -d"
	@echo "  make demo-down    — docker compose -f deploy/docker-compose.yml down"

run:
	go run ./cmd/lb -config $(CONFIG)

test:
	go test ./...

integration:
	go test -tags=integration ./test/integration/...

demo-up:
	docker compose -f deploy/docker-compose.yml up -d

demo-down:
	docker compose -f deploy/docker-compose.yml down