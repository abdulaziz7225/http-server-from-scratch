# Observability

Local stack: Prometheus + Grafana + Jaeger.

## Start

```bash
docker compose up -d
OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317 go run ./cmd/httpserver
```

- Grafana — http://localhost:3002
- Jaeger — http://localhost:16686
- Prometheus — http://localhost:9091

## Traffic

```bash
while true; do
  curl -ks -X POST https://localhost:8443/users -d '{"name":"alice"}' > /dev/null
  curl -ks https://localhost:8443/users  > /dev/null
  curl -ks https://localhost:8443/health > /dev/null
  sleep 0.5
done
```

A few 404s:

```bash
for i in $(seq 1 5); do curl -ks https://localhost:8443/missing > /dev/null; done
```

## Prometheus / Grafana Explore — PromQL

```promql
sum(rate(http_requests_total[1m]))
sum by (route)  (rate(http_requests_total[1m]))
sum by (status) (rate(http_requests_total[1m]))
histogram_quantile(0.95, sum by (le, route) (rate(http_request_duration_seconds_bucket[5m])))
http_requests_in_flight
sum(rate(http_requests_total{status=~"4..|5.."}[5m])) / sum(rate(http_requests_total[5m]))
```

In Grafana: **Explore → Prometheus** datasource, paste, run.

Quick dashboard: **Dashboards → New → Import**, ID `13770`, Prometheus datasource.

## Jaeger

Search panel:

- Service: `httpserver`
- Operation: `POST /users`, `GET /users`, `DELETE /users/{id}`, etc.
- Tags filter: `http.status_code=404`, `http.method=POST`, `http.target=/users`
- Min Duration: `1ms`

Lookup by trace_id: copy the `trace_id` field from any JSON log line, paste into the search box at the top of the Jaeger UI.

## Stop

```bash
docker compose down
```
