# Metrics (Prometheus)

qinqin can export [Prometheus](https://prometheus.io/) metrics: request rates, latency and errors by route, requests
in flight, sync rounds, sign-in failures and throttles, pack imports, server backups, the mail queue, AI calls,
release checks, the database and WAL size, and the Go runtime. **Metrics are off by default.**

Without Prometheus, Server admin → Server totals (#338) shows the main failure counters since the server started
(mails, backups, sync, AI, update checks, refused sign-ins): the same numbers, read inside the server.

## Switching them on

Metrics are served on a **separate listener**, never on the app's port: the address you put in front of qinqin (your
reverse proxy, the published port 8080) has no `/metrics`, with or without a token.

| Variable | Meaning |
|---|---|
| `QINQIN_METRICS_ADDR` | `host:port` of the metrics listener, for example `127.0.0.1:9090`. Empty (the default): metrics are off |
| `QINQIN_METRICS_TOKEN` | A bearer token a scrape must send (`Authorization: Bearer <token>`). At least 32 printable characters without spaces; generate one with `head -c 32 /dev/urandom \| base64`. Optional on a loopback address, **required on any other** |
| `QINQIN_METRICS_TOKEN_FILE` | The same token read from a file (a Docker secret); a trailing line break is ignored. Set this or `QINQIN_METRICS_TOKEN`, not both |

- **Loopback** (`127.0.0.1:9090`, `[::1]:9090`, `localhost:9090`): reachable only from the same machine (inside a
  container: from the same container). A token is optional.
- **Any other address** (`:9090`, `0.0.0.0:9090`, a LAN address), which a Prometheus in another container needs: the
  server **refuses to start without a token**. Keep the port on a private network as well; a token is not a reason
  to publish it.
- A wrong or missing token is answered `401`. The listener serves only `GET /metrics` (and `HEAD`); everything else
  is `404`.
- A bad address, a short token or both token variables set stop the server at start with a message naming the
  variable (never the token).

The image does not `EXPOSE` 9090 and the compose file does not publish it.

## Scraping with Prometheus in the same compose stack

Put a `docker-compose.override.yml` next to `docker-compose.yml` (plain compose reads it automatically; in Portainer
add the same keys to the stack):

```yaml
services:
  qinqin:
    environment:
      QINQIN_METRICS_ADDR: ":9090"
      QINQIN_METRICS_TOKEN_FILE: /run/secrets/qinqin_metrics_token
    secrets:
      - qinqin_metrics_token
    networks: [default, metrics]
  prometheus:
    image: prom/prometheus:latest # pin a release you have checked
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml:ro
    secrets:
      - qinqin_metrics_token
    networks: [metrics]
    # no ports: open Prometheus through your reverse proxy or an SSH tunnel

networks:
  metrics:
    internal: true # no route to the outside; only qinqin and Prometheus

secrets:
  qinqin_metrics_token:
    file: ./qinqin-metrics-token.txt # head -c 32 /dev/urandom | base64 > qinqin-metrics-token.txt
```

and a `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: qinqin
    scrape_interval: 30s
    authorization:
      type: Bearer
      credentials_file: /run/secrets/qinqin_metrics_token
    static_configs:
      - targets: ["qinqin:9090"]
```

Port 9090 is never published on the host, and the `metrics` network is internal, so only Prometheus reaches it.

**Without Docker** (the binary on a host, Prometheus on the same host): `QINQIN_METRICS_ADDR=127.0.0.1:9090` and a
target `127.0.0.1:9090`, no token needed. To check by hand: `curl -s 127.0.0.1:9090/metrics | head`, or in a container
`docker compose exec qinqin wget -qO- --header "Authorization: Bearer $(cat qinqin-metrics-token.txt)" http://127.0.0.1:9090/metrics`.

## What is exported

| Metric | Labels | What |
|---|---|---|
| `qinqin_http_requests_total` | `route`, `method`, `code` | Requests |
| `qinqin_http_request_duration_seconds` | `route`, `method`, `code` | Request duration (histogram) |
| `qinqin_http_response_bytes_total` | `route`, `method`, `code` | Response body bytes |
| `qinqin_http_requests_in_flight` | — | Requests being served |
| `qinqin_sync_rounds_total` | `direction` (`push`, `pull`), `result` (`ok`, `client_error`, `error`) | Sync requests of signed-in clients |
| `qinqin_sync_pushed_items_total` | — | Events and rows in accepted pushes |
| `qinqin_auth_login_failures_total` | — | Sign-ins with a wrong username or password |
| `qinqin_auth_throttled_total` | `layer` | Requests a sign-in or abuse throttle refused, by the throttle (`pair`, `account`, `client`, `mfa`, `reset`, `signup`, `signup-all`, …) |
| `qinqin_pack_import_duration_seconds` | `type`, `result` | Uploaded pack imports (histogram) |
| `qinqin_backup_runs_total` | `kind`, `result` | Server backups (`server`: the admin's download) |
| `qinqin_backup_duration_seconds` | `kind`, `result` | Their duration (histogram) |
| `qinqin_backup_last_success_timestamp_seconds` | `kind` | Time of the last successful backup since the start |
| `qinqin_mail_deliveries_total` | `result` (`sent`, `failed`, `dropped`) | Queued mails |
| `qinqin_mail_queue_length` | — | Mails waiting |
| `qinqin_ai_calls_total` | `provider`, `result` | AI provider calls; an administrator's own endpoint is `custom` |
| `qinqin_update_checks_total` | `result` | Release checks against GitHub |
| `qinqin_db_file_bytes` | `file` (`db`, `wal`, `shm`) | The database file, its write-ahead log and its index |
| `qinqin_db_schema_version` | — | The newest applied migration |
| `qinqin_build_info` | `version`, `commit`, `goversion` | Always 1 |
| `go_*`, `process_*` | | The Go runtime (goroutines, heap, GC) and the process (CPU, memory, open files) |

`route` is the route **pattern** (`/api/workspaces/{id}`), whether the request came with the session cookie or an
access token; `/` for the web app, `unmatched` when no route matched.
`method` is a standard method or `other`; `code` is the status class (`2xx` … `5xx`). Counters start at zero when the
server starts.

### Deliberately not exported

No user ids, user names, emails, IP addresses or user agents; no paths, query strings or ids from a path (download
tickets and reset links live there); no book, deck or workspace names, no search terms, no pack ids, no AI model
names, no mail recipients, no tokens. The instrumentation never reads a request body or an `Authorization` header of
the app's requests. A label that a request could choose (a method, a pack type, a custom AI endpoint) is mapped onto
a fixed set first, so the number of series stays bounded. There is no tracing (OpenTelemetry).

## Grafana

There is no bundled dashboard yet. A first one, with Prometheus as the data source:

- Request rate by route: `sum by (route) (rate(qinqin_http_requests_total[5m]))`
- Error rate: `sum(rate(qinqin_http_requests_total{code="5xx"}[5m])) / sum(rate(qinqin_http_requests_total[5m]))`
- 95th percentile latency by route:
  `histogram_quantile(0.95, sum by (le, route) (rate(qinqin_http_request_duration_seconds_bucket[5m])))`
- Database and WAL size: `qinqin_db_file_bytes`
- Sync rounds by result: `sum by (direction, result) (rate(qinqin_sync_rounds_total[5m]))`
- Sign-in failures and throttles: `rate(qinqin_auth_login_failures_total[5m])`,
  `sum by (layer) (rate(qinqin_auth_throttled_total[5m]))`
- Mail: `qinqin_mail_queue_length`, `sum by (result) (rate(qinqin_mail_deliveries_total[1h]))`
- Memory and goroutines: `go_memstats_heap_inuse_bytes`, `go_goroutines`

Useful alerts: a 5xx rate above a few percent, a growing WAL (`qinqin_db_file_bytes{file="wal"}` above a few hundred
MB for an hour), mail failures, and no successful backup for longer than your schedule.

## Cost

With metrics off nothing is measured. With metrics on, each request costs well under a microsecond more (measured
about 0.6 µs on a 2.1 GHz server core, `BenchmarkInstrument` in `server/internal/metrics`); a scrape reads the
database file sizes and runs one small query.
