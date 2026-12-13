# Architecture

HTTP/1.1 reverse-proxy load balancer. Configuration is YAML loaded at startup.

## Request flow

```mermaid
flowchart LR
  Client --> Listener
  Listener --> Proxy
  Proxy --> Balancer
  Balancer --> Pool
  Pool --> BackendA
  Pool --> BackendB
  Pool --> BackendC
  Health --> Pool
  Config --> Listener
  Config --> Pool
  Config --> Health
```

1. **Client** connects to the **listener** (`internal/server`).
2. **Proxy** (`internal/proxy`) handles each request as an `http.Handler`.
3. **Balancer** (`internal/balancer`) calls **Pool** (`internal/pool`) to **Pick** a healthy backend.
4. Proxy forwards to the backend origin and streams the response back.
5. **Health** (`internal/health`) runs in the background and updates pool membership state.

## Package responsibilities

### `internal/config`

- Read and parse YAML into typed structs.
- Validate: non-empty backends, unique IDs, valid URLs, supported `balancer.algorithm`, positive timeouts.
- Fail fast at startup on invalid config.

### `internal/pool`

- Hold backend metadata from config plus runtime healthy/down flag.
- Thread-safe `MarkUp` / `MarkDown` (names TBD at implementation).
- Expose iteration or snapshot for balancers over **healthy** backends only.

### `internal/balancer`

- Interface shape (conceptual): `Pick(ctx context.Context) (backend, error)`.
- MVP: round-robin with atomic index modulo healthy count.
- Post-MVP: weighted RR, least-conn, etc.

### `internal/proxy`

- Implement `http.Handler`.
- Rewrite request URL to selected backend scheme/host.
- Preserve method, path, query, body; forward headers except hop-by-hop.
- Use a shared `http.Transport` for connection reuse.

### `internal/health`

- If `health_check.enabled`, run periodic probes per backend.
- `GET {backend.url}{health_check.path}` with configured timeout.
- Apply consecutive success/failure thresholds before toggling state.
- On disable, treat all backends as healthy at start (policy TBD in D6).

### `internal/server`

- Build `http.Server` from `listener` config.
- Mount proxy on `/` (or configurable later).
- Mount `GET /-/health` for LB liveness (no backend call).
- Graceful shutdown on signals.

### `cmd/lb`

- Parse flags (`-config`), load config, construct dependencies, run server.

## Config → runtime wiring

```mermaid
flowchart TB
  YAML[configs/*.yaml]
  YAML --> ConfigPkg[internal/config]
  ConfigPkg --> Server[internal/server]
  ConfigPkg --> Pool[internal/pool]
  ConfigPkg --> Health[internal/health]
  Pool --> Balancer[internal/balancer]
  Balancer --> Proxy[internal/proxy]
  Proxy --> Server
  Health --> Pool
```

## Concurrency notes (for implementation)

- Pool state: prefer `sync.RWMutex` or per-backend `atomic` flags; avoid holding locks during proxy I/O.
- Round-robin index: `atomic.Uint64` or mutex; reset behavior when healthy set size changes is acceptable for MVP.
- Health workers: one goroutine per backend is fine for MVP; shared ticker pool later if needed.

## Security notes (MVP)

- No TLS: suitable for local/dev only.
- Do not forward `X-Forwarded-*` unless you deliberately add trusted proxy semantics later.
- Admin `/-/health` is unauthenticated; keep off public interfaces in real deployments until hardened.

## Explicit non-goals (MVP)

See [README.md](../README.md#mvp-non-goals).