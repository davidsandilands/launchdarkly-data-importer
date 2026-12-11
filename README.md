# LaunchDarkly data packs

Standard, versioned metric packs that bring LaunchDarkly usage and adoption data into the metrics tools you already run: Prometheus, Grafana, Datadog and Splunk.

**This is an experiment, not a supported LaunchDarkly product. It is example code and is not meant for production use.**

```
your scraper ──> ld-pack-exporter :9712/metrics ──> LaunchDarkly REST API (GET only)
     │
     └──> your metrics backend
```

One small, stateless container calls the LaunchDarkly API and serves the results in Prometheus format. Your existing Prometheus, Alloy, Datadog Agent or OTel Collector scrapes it. The container has no database, keeps nothing on disk, and needs only outbound HTTPS to LaunchDarkly.

**The metric contract is the product.** Each pack's `CONTRACT.md` defines its metric names, units, labels and meanings, and they are versioned. The exporter can be replaced without changing your queries.

## Packs

| Pack | Status | Contract |
|---|---|---|
| `usage` | v1 draft | [packs/usage/CONTRACT.md](packs/usage/CONTRACT.md) |
| `chargeback` | v1 draft | [packs/chargeback/CONTRACT.md](packs/chargeback/CONTRACT.md) |

Planned packs are listed in [catalog.md](catalog.md). The rules every pack follows are in [docs/pack-spec.md](docs/pack-spec.md).

## Quick start (local trial)

```sh
cd deploy/compose
mkdir -p secrets && printf '%s' "$LD_API_TOKEN" > secrets/ld_api_token
docker compose up --build
```

- Metrics: http://localhost:9712/metrics
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (example dashboard in the "LaunchDarkly (unsupported examples)" folder)

Run without Docker:

```sh
LD_API_TOKEN=api-xxxx go run ./cmd/ld-pack-exporter
```

## Deploy

- **Kubernetes:** [deploy/helm/ld-pack-exporter](deploy/helm/ld-pack-exporter). Create a Secret holding the token, then `helm install`. Set `serviceMonitor.enabled=true` if you run prometheus-operator.
- **Scrape configs:** [scrape/](scrape) has snippets for Prometheus, Grafana Alloy, the Datadog Agent (OpenMetrics) and the Splunk OTel Collector. Scrape every 5 minutes with a 60-second timeout. The data changes at most a few times a day.

### Configuration

| Env var | Default | Notes |
|---|---|---|
| `LD_API_TOKEN` / `LD_API_TOKEN_FILE` | (required) | Reader-scoped token. `_FILE` is for mounted secrets. |
| `LD_BASE_URL` | `https://app.launchdarkly.com` | Set this for federal or EU instances. |
| `PACKS` | `usage` | Comma-separated list, for example `usage,chargeback`. |
| `CACHE_TTL` | `10m` | How long one API fetch is reused across scrapes. |
| `PACK_DIR` | (built-in) | Load pack definitions from disk instead. |
| `LISTEN_ADDR` | `:9712` | |

## Documented metrics

Every metric is documented from the same file that defines it, so the docs match what the container serves.

```sh
docker run --rm ld-pack-exporter docs             # catalog of every metric the image serves
docker run --rm ld-pack-exporter docs -format reference   # one-page tables: metric, definition, API call
docker run --rm ld-pack-exporter docs -format json
```

The one-page reference for everything in this repo is [docs/metric-reference.md](docs/metric-reference.md): an at-a-glance table of every metric, then per pack the definitions, the exact API calls and parameters, the labels and what to read before building on it.

A running container serves the same at `http://localhost:9712/docs` (Markdown) and `http://localhost:9712/metrics.json`. For each metric the docs give its type, unit, labels, source API call, meaning, example output and series estimate, plus the semantics to read before building on it (resets, lag, what absent means).

Each pack's `CONTRACT.md` and `docs/metric-reference.md` are generated from the `pack.yaml` files. After editing a pack, run `make docs`. `make test` fails if either is stale, and also fails if the exporter serves a metric, label or help text that the docs do not describe.

## Showback

The usage pack gives raw usage by project and environment. Two things stay with you:
- the project-to-team mapping
- your internal rate

Both are joined in at query time. See [packs/usage/examples/promql.md](packs/usage/examples/promql.md) and the example [recording rules](packs/usage/examples/recording-rules.yml).

## Things to know before you rely on this

- **Showback, not billing.** Your LaunchDarkly invoice and contract are the source of truth. No pricing logic ships here.
- **Values are month-to-date and stamped at scrape time.** They reset on the 1st of each month (UTC), and data can lag by up to a day. See [contract semantics](packs/usage/CONTRACT.md#semantics-read-before-you-build-on-this).
- **No history.** Charts start when you install the exporter. There is no backfill.
- **Token.** Use a service token with a custom role that can only read usage. Store it as a secret and rotate it. The exporter only makes GET requests.
- **Cost on Datadog.** Every series is a custom metric. The usage pack produces about `(project, environment pairs) × 5 + 16` series. See [cardinality](packs/usage/CONTRACT.md#cardinality).
- **Privacy.** Output is aggregated to project and environment. It never contains member, user or context data. You own retention in your backend.
- **Beta APIs.** The usage API is in beta at LaunchDarkly, and the pack pins `LD-API-Version: beta`. If the API changes shape, the golden test fails and the pack is updated. Your metric names stay the same.

## Demo data

`demo/seed` sends synthetic client-side traffic to an account you own, so the chargeback pack has something to show: four tagged applications with overlapping users, plus some untagged traffic that lands in `unknown`. It needs only a client-side ID, which is not a secret. Context keys are deterministic, so running it again does not inflate the counts.

```bash
make seed CLIENT_ID=<client-side-id>           # prints the plan
make seed CLIENT_ID=<client-side-id> SEND=1    # sends it
```

Only use it on an account you are happy to fill with fake usage. The usage API can take a while to show new traffic.

## Development

```sh
make test     # go vet + unit tests + golden test against recorded API responses
make build
make image
```

Layout:
- `cmd/ld-pack-exporter`: the binary
- `internal/exporter`: the collector and response parsers
- `internal/ldapi`: the API client (version pinning, 429 backoff)
- `packs/`: pack definitions, embedded into the binary at build time

How the runtime choice was made: [docs/spike-2026-10-15.md](docs/spike-2026-10-15.md).

## License

Apache 2.0. See [LICENSE](LICENSE).
