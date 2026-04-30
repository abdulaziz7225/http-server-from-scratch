# Structure

## `cmd/httpserver/`

- **`main.go`** — wiring only. Sets the slog handler, signal context, builds tracer / cert / TLS listener / mux + middleware chain, then calls `serve`. Flushes the tracer after `serve` returns.
- **`serve.go`** — the accept loop, in-flight `WaitGroup`, plaintext metrics sidecar, and graceful drain. Closes the listener on signal, waits for in-flight requests (10s timeout), shuts down the metrics server.
- **`cert.go`** — generates an in-memory ECDSA P-256 self-signed cert at startup. Used by `main.go` for `tls.Listen`.

## `internal/http1/`

- **`handler.go`** — `HandleConnection(conn, http.Handler)`. Wraps the conn in a `bufio.Reader`, calls the parser, sets `r.RemoteAddr`, builds a `Response`, dispatches to the handler. Called once per connection from `serve`.
- **`response.go`** — custom `http.ResponseWriter` over a `net.Conn`. `WriteHeader` flushes status line + headers immediately; `Write` flushes them implicitly on first call.
- **`parser/parser.go`** — parses the HTTP/1.1 request line, headers, and `Content-Length`-bounded body off a `bufio.Reader`. Returns an `*http.Request`.

## `internal/users/`

- **`users.go`** — `User` struct and `Store` (concurrent `map[string]User` with `sync.RWMutex`, atomic ID counter).
- **`handler.go`** — HTTP handlers wrapping `*Store`: `List`, `Create`, `Update`, `Delete`. Registered against the mux in `main.go`.
- **`*_test.go`** — store + handler tests (`httptest`-based for handlers).

## `internal/middleware/`

Wrap the mux in `main.go`, applied outermost-first as `Tracing → Logging → Metrics → mux`.

- **`respwriter.go`** — `responseWriter` wrapper that captures status code + bytes written. Used by all three middlewares below.
- **`logging.go`** — emits one structured slog line per request with `trace_id` from the active span.
- **`metrics.go`** — Prometheus counter / histogram / gauge keyed by `r.Pattern` (the route template).
- **`tracing.go`** — starts an OTel server span per request, names it `"{method} {route}"`. Reads the global `TracerProvider` set by `observability`.

## `internal/observability/`

- **`tracing.go`** — `InitTracer` registers the global OTel `TracerProvider`. Picks the OTLP gRPC exporter if `OTEL_EXPORTER_OTLP_ENDPOINT` is set, stdout otherwise. Returns a shutdown func called from `main.go` after `serve`.

## `observability/`

- **`prometheus.yml`** — single scrape job pointed at `host.docker.internal:9090` (the app's plaintext metrics port).
- **`grafana/provisioning/datasources/datasources.yml`** — auto-registers Prometheus + Jaeger as Grafana datasources.
- **`README.md`** — commands and queries for the dashboards.

## Top level

- **`docker-compose.yml`** — Prometheus, Grafana, Jaeger. Mounts the configs under `observability/`. App stays on the host.
- **`go.mod`** — module path `http_from_scratch`, Go 1.26.
- **`http/*.http`** — manual API requests for VS Code REST Client / JetBrains HTTP Client.
- **`README.md`** — project overview, run + test commands.
- **`CLAUDE.md`** — deeper architectural notes (for tooling that reads it).
- **`ROADMAP.md`** — what's planned next.
- **`references/`** — read-only alternate implementation. Not part of the build target.
