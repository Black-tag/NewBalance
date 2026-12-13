# NewBalance

Plain Go HTTP/1.1 load balancer (reverse proxy). MVP scope: YAML config, round-robin over healthy backends, active health checks, graceful shutdown, and a Docker Compose dev stack.

This is not production-grade nginx replacement yet—we grow there incrementally.

## Project layout

```text
cmd/lb/              Entry point (Week 1)
internal/config/     YAML load and validation
internal/server/     Listener and lifecycle
internal/proxy/      Reverse proxy handler
internal/pool/       Backend registry and health state
internal/balancer/   Backend selection (round-robin for MVP)
internal/health/     Active health check workers
configs/             Example configuration
deploy/              Docker Compose for mock backends
docs/                Architecture and roadmap
test/integration/    Black-box tests (Week 2)
```

## Roadmap

See [docs/ROADMAP.md](docs/ROADMAP.md) for the two-week MVP day-by-day plan.

Architecture and package contracts: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Configuration

Copy or edit [configs/example.yaml](configs/example.yaml). Config is read at startup only (no hot reload in MVP).

## Running (once implemented)

```bash
make run
# or
go run ./cmd/lb -config configs/example.yaml
```

## Demo stack (Week 2)

```bash
make demo-up
make run
make demo-down
```

## Makefile

```bash
make help
make test
make integration   # Week 2+
```

## MVP non-goals

- TLS termination, HTTP/2, WebSocket upgrades
- Rate limiting, authentication
- Service discovery, config hot reload
- Weighted round-robin, least connections, sticky sessions (post-MVP backlog)

## License

Add a license when you are ready to open-source or distribute.