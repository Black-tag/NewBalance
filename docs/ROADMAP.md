# Two-week MVP roadmap

Pacing assumes roughly 2–4 focused hours per day; compress or stretch as needed.

## MVP exit criteria (end of day 10)

- YAML-driven listener and at least two backends
- Round-robin over **healthy** backends only
- Periodic HTTP active health checks
- Graceful shutdown and basic request logging
- Reproducible demo via Docker Compose and documented `curl` checks

---

## Week 1 — Bytes flow through the LB

### D1 — Repo and config contract

- [x] Scaffold: `go.mod`, package layout, `configs/example.yaml`
- [x] `internal/config`: structs, YAML unmarshal, validation
- [x] Unit tests for valid config, missing backends, bad URLs, unknown algorithm

**Done when:** `go test ./internal/config/...` passes.

### D2 — Front door

- [ ] `cmd/lb/main.go`: `-config` flag, load config, start `http.Server`
- [ ] Admin path `GET /-/health` returns 200 (“LB alive”)
- [ ] User traffic returns 502 until proxy is wired (acceptable)

**Done when:** `curl localhost:8080/-/health` succeeds.

### D3 — Single-backend proxy

- [ ] Hardcode or use first backend only
- [ ] Full reverse proxy: method, path, query, body, headers
- [ ] Strip or normalize hop-by-hop headers (`Connection`, `Upgrade`, etc.)

**Done when:** `curl` through LB matches direct backend response.

### D4 — Pool and round-robin

- [ ] Wire all backends from config into `internal/pool`
- [ ] `internal/balancer`: round-robin over pool members
- [ ] Log `backend_id` per request

**Done when:** repeated `curl` cycles backend-a → b → c.

### D5 — Timeouts and errors

- [ ] Apply listener timeouts from config
- [ ] Shared `http.Transport` with dial/timeouts
- [ ] Map failures to 502/504 appropriately

**Week 1 exit:** Rotation works; stopped backend causes errors until health (D6).

---

## Week 2 — MVP you can demo

### D6 — Active health checks

- [ ] `internal/health`: periodic GET `backend.url + health_check.path`
- [ ] Flip pool state after healthy/unhealthy thresholds
- [ ] RR skips down backends; log transitions

### D7 — Graceful shutdown

- [ ] `SIGINT` / `SIGTERM`: stop accepting, drain in-flight requests
- [ ] Stop health workers cleanly

### D8 — Observability minimum

- [ ] Access log: method, path, status, backend_id, latency
- [ ] Honor `logging.level` / `format` at a basic level

### D9 — Dev stack

- [ ] Finish `deploy/docker-compose.yml`: three distinguishable HTTP backends
- [ ] README “5-minute demo” section with exact `curl` commands

### D10 — Integration test and hardening

- [ ] `test/integration`: assert RR and unhealthy skip (tag `integration`)
- [ ] Fix races or leaks found under light load

---

## Daily checklist template

Copy for each day:

```text
Date:
Day:
Goal:
- [ ] Task 1
- [ ] Task 2
Blockers:
Notes:
```

---

## Post-MVP backlog (week 3+)

1. Weighted round-robin  
2. Least connections  
3. Sticky session (cookie)  
4. Config reload (SIGHUP or file watch)  
5. TLS on listener; optional backend TLS  
6. Prometheus metrics, pprof  
7. Connection limits, max requests per connection  