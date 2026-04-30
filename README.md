# HTTP/1.1 Server from Scratch in Go

A learning project: a hand-rolled HTTP/1.1 server built directly on raw TCP sockets, that bridges into Go's standard `net/http` types (`*http.Request`, `http.ResponseWriter`, `*http.ServeMux`). The wire protocol is parsed by hand; everything above it (routing, JSON, handlers) is plain `net/http`.

## Features

- **Custom HTTP/1.1 parser** — request line, headers, and `Content-Length`-bounded body, written directly against `bufio.Reader`. Method allowlist: GET / POST / PUT / DELETE.
- **Custom `http.ResponseWriter`** — flushes the status line and headers on `WriteHeader` (or on the first `Write`), streams the body straight into `net.Conn`.
- **Standard library bridge** — parsed requests are dispatched through `http.ServeMux`, so handlers are written like any normal Go HTTP handler. Method-aware patterns (Go 1.22+) are used: `"POST /users"`, `"PUT /users/{id}"`.
- **HTTPS** — `tls.Listen` with an ECDSA P-256 self-signed certificate generated in memory at startup. Valid for 24h, regenerated on every restart. No cert files on disk.
- **REST API** for an in-memory users store:
  - `POST /users` — create (returns 201)
  - `GET /users` — list
  - `PUT /users/{id}` — update (404 if missing)
  - `DELETE /users/{id}` — remove (204 on success, 404 if missing)
- **Operational endpoints** — `/health` and `/metrics` (uptime, goroutine count, alloc bytes).
- **Goroutine-per-connection** with a `sync.RWMutex`-guarded store; tested under `-race`.

## Run

```bash
go run ./cmd/httpserver
```

Server listens on **`https://localhost:8443`**. The cert is self-signed, so clients need to skip verification (`curl -k`, browser "Proceed anyway").

## Test

### Automated

```bash
go test ./... -v          # all packages
go test -race ./... -v    # with race detector — recommended when touching the store or response writer
```

### Manual (curl)

```bash
curl -k https://localhost:8443/health
curl -k https://localhost:8443/metrics

curl -k -X POST   https://localhost:8443/users      -d '{"name":"Abdulaziz"}'
curl -k           https://localhost:8443/users
curl -k -X PUT    https://localhost:8443/users/1    -d '{"name":"Konstantin"}'
curl -k -X DELETE https://localhost:8443/users/1
```

### Manual (.http files)

[http/system.http](http/system.http) and [http/users.http](http/users.http) contain runnable requests for the VS Code
