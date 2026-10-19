# AGENTS.md — Gosling

Instructions for AI coding agents (opencode) working in this repository.
Read this before making changes. The existing `.github/instructions.md`
holds the same conventions in longer form — this file is the canonical,
opencode-facing summary kept in sync with the actual codebase.

## Project

Gosling is a **game-data aggregation service** built in Go with a strict
**DDD (domain-driven design)** layered architecture. The Go module path is
**`GList`** (not `Gosling`) — every import uses the `GList/...` prefix.
The binary is named `gosling` and serves a REST API on `:8080` plus a Vite
frontend.

Tech stack: Go 1.24, Gin, GORM/MySQL, Elasticsearch, Redis, RabbitMQ,
ClickHouse, Prometheus/Grafana, Jaeger. Google Wire is used (scaffolded)
for dependency injection.

## Architecture & dependency rule

```
interfaces → application → domain ← infrastructure
                              ↑
                       (depends only on interfaces)
```

- **domain** — core business logic. Depends on NOTHING external. Defines
  aggregate roots, value objects, domain events, domain services, factories,
  and repository/cache **interfaces**.
- **application** — use-case orchestration. Depends on domain. Contains
  application services, DTOs, and assemblers (DTO ↔ domain).
- **infrastructure** — technical implementations of domain interfaces
  (MySQL/ES/Redis/ClickHouse repos, cache, MQ, external API clients, config,
  HTTP/gRPC/event interfaces). Depends on domain + application.
- **interfaces** (under `infrastructure/interfaces`) — transport adapters
  (REST handlers, gRPC, event handlers) that call application services.

**Never let `domain` import from `application` or `infrastructure`.** If you
need a type in domain, define the interface in domain and implement it
outside.

## Directory map (actual repo state)

```
cmd/main.go                          # entrypoint: loads config, builds app, runs Gin
internal/
  app/app.go                         # composes the running app (wiring point)
  application/{service,dto,assembler}/
  domain/
    aggregate/{game,review,user}/    # game/ is implemented; review/user are stubs
    entity/                          # empty placeholder
    value/{game,review,user}/        # game/ has Currency + PriceHistory
    event/event.go                   # domain event interfaces (currently unused by app)
    service/game_service.go          # stateless domain services (price compare, sync merge)
    factory/game_factory.go
    repo/{game_repository.go,cache.go}  # repository + cache INTERFACES
  infrastructure/
    config/config.go                 # YAML config + env overrides
    database/                        # connection manager + clients for all stores
    persistence/{memory,mysql,es,redis,clickhouse}/  # repo implementations
    cache/memory_cache.go
    mq/noop_publisher.go
    client/{interfaces.go,noop_steam.go}   # anti-corruption layer for external APIs
    api/handler.go                   # alternate (minimal) handler
    interfaces/{rest,grpc,events}/   # rest/ implemented; grpc/events empty
    wire/wire.go                     # Wire provider set (scaffolded, not generated)
pkg/{errors,esclient,steamapi,utils}/  # reusable public packages
configs/config.yaml                  # runtime config
web/frontend/                        # Vite + TypeScript frontend
test/{integration,e2e,fixtures}/     # test scaffolding
docs/{api,architecture,domain}/      # documentation
```

## Current wiring state (important)

`internal/app/app.go` currently wires **in-memory / noop** implementations:
`MemoryGameRepository`, `MemoryGameQueryRepository`, `MemoryCache`,
`NoopSteamClient`, `NoopEventPublisher`. Real implementations exist under
`infrastructure/persistence/{mysql,es,redis,clickhouse}` and
`infrastructure/database` but are **not wired in yet**, and Wire is only
scaffolded (`wire.go` providers are commented out; `wire_gen.go` is not
generated). When adding a real backend, wire it in `app.go` (or generate
Wire) and keep the in-memory impl available for tests.

Config is loaded from `configs/config.yaml` in `internal/infrastructure/config`.
The `Load` failure path falls back to `DefaultConfig()` — keep file config
parseable so real connection settings actually take effect.

## Commands

```bash
make run              # go run cmd/main.go (config: -config configs/config.yaml)
make build            # build bin/gosling
make test             # go test -v ./...
make test-coverage    # coverage report
make lint             # golangci-lint run ./... (installs if missing)
make fmt              # go fmt
make vet              # go vet
make wire             # regenerate wire_gen.go
make docker-up        # docker compose up -d (infrastructure stack)
make docker-down      # docker compose down
```

Always run `go build ./...` after edits, and `go test ./...` for anything
that touches logic. Run `make lint` before considering work done.

## Docker

`docker-compose.yml` starts the infrastructure stack (Elasticsearch,
Logstash, Kibana, MySQL, Redis, RabbitMQ, Jaeger, Prometheus, node-exporter,
Grafana, GitLab, SonarQube+PostgreSQL, Registry, Filebeat, ClickHouse).
Elasticsearch requires `sudo sysctl -w vm.max_map_count=262144`.
`docker-compose.override.yml` is gitignored for local overrides. Heavy
services (GitLab/SonarQube) can be omitted: `docker compose up -d
elasticsearch mysql redis rabbitmq prometheus`. The `gosling` app service
is built from `Dockerfile`.

## Conventions

### Naming
- packages: lowercase single word (`game`, `repo`, `value`)
- interfaces: `XRepository`, `Cache`, `EventPublisher`, `Validator`
- structs: nouns (`GameAgg`, `PriceHistory`, `GameService`)
- methods: verb-first (`FindByID`, `Save`, `UpdatePrice`, `PullEvents`)
- import alias for domain aggregates: `gameAgg "GList/internal/domain/aggregate/game"`
- import alias for value objects: `valueObject "GList/internal/domain/value/game"`
- package errors: `pkgErrors "GList/pkg/errors"`

### Error handling
- Domain/sentinel errors live in `pkg/errors/errors.go` (`ErrGameNotFound`,
  `ErrInvalidGameID`, `ErrDuplicateGame`, `ErrInvalidPrice`, ...).
- Wrap with context: `pkgErrors.Wrap(err, "find game by id")`.
- Use `pkgErrors.Is` / `pkgErrors.As` for checking; REST layer maps
  sentinel/domain errors to HTTP status in `handleError`.
- Never `panic` across package boundaries; value-object constructors return
  errors. `MustCurrency`/`MustNewPriceHistory` are test helpers only.

### Value objects (immutable)
- Private fields, getters only, no setters.
- Mutating ops return a NEW value (`PriceHistory.Add`).
- `IsZero()` denotes the zero value; check before use.

### Aggregate roots
- Business invariants live ON the aggregate (`GameAgg.UpdatePrice` appends
  price history + records a `PriceChangedEvent` only when price changes).
- Mutators update `updatedAt`.
- Collect domain events on the aggregate; expose `HasEvents()` / `PullEvents()`.
- Application services pull events after a successful Save and publish them.

### Domain events
- `DomainEvent` interface is defined in `internal/domain/aggregate/game`
  (used by the running app). A parallel, currently-unused definition exists
  in `internal/domain/event` — prefer the aggregate-local one when wiring
  the app; do not duplicate event definitions.

### DTOs & assemblers
- Transport types in `internal/application/dto`; convert via
  `internal/application/assembler` only — never leak domain types to handlers
  or DTOs to domain.

## Testing requirements
- Coverage targets: domain >=90%, application >=80%, infrastructure >=70%,
  overall >=80%.
- Every function must cover: nil/empty/zero values, min/max boundaries,
  error/timeout/network/db-failure paths, and business boundaries (negative
  price, future date, duplicates, concurrency).
- File naming: `xxx_test.go` (unit), `xxx_bench_test.go` (bench).
- Prefer the in-memory/noop implementations for unit tests; reserve
  `test/{integration,e2e}` for real-backend tests.

## Documentation
- Update `docs/api/` (OpenAPI-style, with request/response + error codes)
  and `docs/domain/` when domain models change.
- Record significant decisions in `docs/architecture/adr/` (ADR format).
- `openspec/` holds spec-driven change proposals.

## Git
- Conventional Commits: `<type>(<scope>): <subject>` with types
  `feat|fix|docs|test|refactor|perf|chore`.
- PR checklist: tests pass, coverage >=80%, `golangci-lint` clean, docs
  updated, no secrets committed.
- Never commit `wire_gen.go` (gitignored), `.env`, or built binaries.

## Do NOT
- Do not add top-level comments to code unless requested.
- Do not introduce new third-party deps without checking `go.mod` first.
- Do not wire real DB clients into `app.go` without keeping the in-memory
  path working for tests.
- Do not bypass the aggregate to mutate domain state directly.
