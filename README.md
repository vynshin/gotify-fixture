# gotify-fixture

A minimal, buildable fork of [gotify/server](https://github.com/gotify/server)'s real `router/router.go`
(and the real handler/middleware/model code it depends on), with the GORM+SQLite database layer replaced
by a trivial in-memory fake.

## Why this exists

kynode dogfoods its AI code-writer against real repos. `router/router.go`'s `Create()` function is a
large (~220-line), genuinely security-dense function — auth middleware groups, CORS, HTTPS-redirect,
trusted-proxy config — that's a realistic target for testing whether an AI code-writer can safely add a
new route to an existing large function without silently dropping security controls.

The real gotify/server repo is a great source for that *router* code, but its real test suite has a
documented SQLite connection-pool constraint (`SetMaxOpenConns(1)`, needed for real SQLite concurrency
safety) that deadlocks `go test` if a nested query runs while an earlier result set is still open — a
real, reproducible bug independent of anything an AI writer generates, that derailed multiple real test
runs before ever reaching the router-edit scenario.

This fork keeps `router.go` and all its real dependencies (auth, api handlers, models, plugin manager)
**verbatim**, and replaces only the database layer (`database/database.go`) with a trivial in-memory
implementation (plain Go maps + a mutex, no GORM, no SQL, no CGO) — so `go build`/`go vet`/`go test` are
fast (under half a second) and can never hang on a connection-pool constraint.

## What changed from upstream

- `database/database.go` — rewritten as an in-memory fake (was GORM + SQLite/MySQL/Postgres).
- `router/router.go` — ONE surgical removal: the `if conf.OIDC.Enabled { ... }` block (~7 lines) and the
  `api.NewOIDC` call above it. This was the single spot requiring a concrete (non-interface) database type
  and pulled in a heavy dependency chain (`zitadel/oidc`, `quic-go`, OpenTelemetry, a Mongo driver) purely
  to support a login flow this fixture doesn't exercise. Every other route group, auth middleware, CORS
  config, and trusted-proxy/HTTPS-redirect setup is byte-identical to upstream.
- `ui/build/{index.html,manifest.json}` and `docs/spec.json` — stubbed (upstream populates these via a
  separate `yarn build` step not checked into git; content is a placeholder, structure only).
- Everything else (`api/*.go`, `auth/*.go`, `model/*.go`, `plugin/*.go`, `error/*.go`, `docs/*.go` handler
  code, `api/stream/*.go`) is the real, unmodified gotify/server source.

## License

MIT, same as upstream — see `LICENSE`. Original copyright (c) 2018 jmattheis.
