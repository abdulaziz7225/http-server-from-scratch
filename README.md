# HTTP/1.1 Server from Scratch in Go

A learning project: a hand-rolled HTTP/1.1 server built directly on raw TCP sockets, that bridges into Go's standard `net/http` types (`*http.Request`, `http.ResponseWriter`, `*http.ServeMux`). The wire protocol is parsed by hand; everything above it (routing, middleware, JSON, handlers) is plain `net/http`.

## Features

- **Custom HTTP/1.1 parser** — request line, headers, and `Content-Length`-bounded body, written directly against `bufio.Reader`. Method allowlist: GET / POST / PUT / DELETE.
- **Custom `http.ResponseWriter`** — flushes the status line and headers on `WriteHeader` (or implicitly on the first `Write`), streams the body straight into `net.Conn`.
- **Standard library bridge** — parsed requests are dispatched through `http.ServeMux`. Method-aware patterns (Go 1.22+): `"POST /users"`, `"PUT /users/{id}"`.
- **HTTPS** — `tls.Listen` with an ECDSA P-256 self-signed certificate generated **in memory at startup**. Valid 24h, regenerated on every restart. No cert files on disk.
- **REST API** for an in-memory users store:
  - `POST /users` — create (201)
  - `GET /users` — list
  - `PUT /users/{id}` — update (404 if missing)
  - `DELETE /users/{id}` — remove (204 on success, 404 if missing)
- **Observability** — three middlewares wrap the mux:
  - **Structured JSON logging** (`slog`) — one line per request with `method`, `path`, `route`, `status`, `bytes`, `duration_ms`, `remote`, `trace_id`
  - **Prometheus metrics** at `/metrics` — `http_requests_total{method,route,status}`, `http_request_duration_seconds{method,route}`, `http_requests_in_flight`
  - **OpenTelemetry tracing** — server spans with `http.route` / `http.status_code` attributes, exported to stdout (one-line swap to OTLP when a Collector is added)
- **Graceful shutdown** — `SIGINT` / `SIGTERM` closes the listener, drains in-flight requests with a 10s timeout, flushes pending traces, exits 0.
- **Goroutine-per-connection** with a `sync.RWMutex`-guarded store; tested under `-race`.

## Run

```bash
go run ./cmd/httpserver
```

Server listens on `https://localhost:8443`

## Test

### Automated

```bash
go test ./... -v          # all packages
go test -race ./... -v    # with race detector — recommended when touching the store or response writer
```

### Manual (curl)

```bash
curl -k https://localhost:8443/health
curl -k https://localhost:8443/metrics | grep '^http_'

curl -k -X POST   https://localhost:8443/users      -d '{"name":"Abdulaziz"}'
curl -k           https://localhost:8443/users
curl -k -X PUT    https://localhost:8443/users/1    -d '{"name":"Konstantin"}'
curl -k -X DELETE https://localhost:8443/users/1
```

### Inspect observability output

While the server is running, hit a few endpoints. The server's stdout shows:

- One JSON log line per request, including the `trace_id`
- Pretty-printed trace spans (batched, ~5s flush) with matching `TraceID`

Prometheus metrics are pulled via `curl http://localhost:9090/metrics` (plaintext) or `curl -k https://localhost:8443/metrics` (TLS port). Use the `trace_id` field to join a log line to its span.

### Visualize in Grafana / Jaeger

A docker-compose stack (Prometheus + Grafana + Jaeger) is provided for browser-based exploration:

```bash
docker compose up -d                                                # start the stack
OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317 go run ./cmd/httpserver  # send traces to Jaeger
```

Generate traffic, then open from browser:

- Grafana (datasources pre-provisioned): [http://localhost:3002](http://localhost:3002)
- Jaeger UI: [http://localhost:16686](http://localhost:16686)
- Prometheus query UI: [http://localhost:9091](http://localhost:9091)

```bash
docker compose down                                                  # tear down
```
