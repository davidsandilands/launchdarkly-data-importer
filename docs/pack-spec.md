# Data pack spec

A **data pack** turns one area of the LaunchDarkly REST API into a versioned, Prometheus-format metric contract. Customers scrape that contract into whatever they already run: Prometheus, Grafana Mimir or Cloud, Datadog, Splunk Observability, or anything else that reads OpenMetrics.

Every pack follows the rules below. Rules marked **(enforced)** are checked when the pack loads (`packs/pack.go`) and in CI (`packs/pack_test.go`).

## What a pack contains

```
packs/<name>/
  CONTRACT.md          the metric contract: names, types, units, labels, semantics. This is the product.
  pack.yaml            machine-readable mapping from API responses to the contract
  testdata/            sanitized recorded API responses + expected.prom (golden output)
  examples/            example PromQL and recording rules
  dashboards/          example dashboards, labeled unsupported
```

## Metric rules

- **Prefix** `launchdarkly_` and snake_case. **(enforced)**
- **Names carry base units** where there is one (`_seconds`, `_bytes`). Count-type usage units (MAU, service connections, contexts) are named for the unit itself.
- **Gauges only.** The API returns totals over a period, not monotonically increasing counters, so `_total` is reserved and rejected. **(enforced)**
- **Raw units, never money.** Packs do not include pricing or rates. Customers apply their own.
- **Aggregated only.** No member-level, user-level or context-level data.

## Label rules

- **Allowed labels: `project`, `environment`, `application`.** Nothing else, including flag key, context key, member, SDK version or team. **(enforced)**
- **`application`** is the application ID the SDK sends as `application.id` (the API's `sdkAppId`). It was added for the chargeback pack. Usage the API cannot attribute is labelled `unknown`, never dropped. Cardinality limit: a pack using it should stay under about 500 application series for an account with 100 applications, which means keeping combinations with `project` and `environment` to the ones a report needs.
- Label values are LaunchDarkly **keys**, not display names, because keys stay stable when things are renamed.
- **Team, cost center and business unit are owned by the customer.** They are joined at query time from the customer's own mapping (see `packs/usage/examples/recording-rules.yml`). Packs never ship that mapping.
- If a later pack needs another dimension, such as SDK version for an SDK-currency pack, it must be added here first with a written cardinality limit.

## Cardinality budget

Each `CONTRACT.md` publishes its series count as a formula (for example, projects × environments × metrics). A pack should stay under about 1,000 series for an account with 50 projects and 4 environments. Datadog bills each series as a custom metric, so this number is part of what we tell customers.

## Time semantics

- Values are stamped at scrape time. Each pack documents which point in time a value represents, and exports `launchdarkly_pack_sample_timestamp_seconds`.
- Packs must say how values reset (for example, month-to-date resets on the 1st) and what an absent series means.
- No backfill. History starts when scraping starts.

## API rules

- **Pin the API version** for every metric: `beta` for beta routes, otherwise a dated version such as `20240415`. **(enforced)**
- **GET only.** Read-only tokens.
- Prefer **account-wide aggregated endpoints** that return every project in one call. Fanning out per project or per flag needs a recorded reason in the pack's CONTRACT.md, and must stay within the API rate limits at 5-minute scrapes.
- Supported response shapes are listed in `packs/pack.go`. Today the only one is `series_by_metadata`, the usage API shape. Adding a shape means adding parser code and a golden test.

## Runtime rules

- **Stateless**, apart from an in-memory cache of the last good fetch. No database or disk.
- Outbound HTTPS goes to the LaunchDarkly API only. Inbound traffic comes from the scraper only.
- When a fetch fails, keep serving the last good values and set `launchdarkly_pack_fetch_success` to 0.
- The exposition format is the standard; the runtime is not. If `ld-pack-exporter` were replaced, customer scrape configs and queries would not change. The golden test (`expected.prom`) is what a replacement must reproduce.

## Versioning

- Each pack has a semver `version` in `pack.yaml` **(enforced)**, exported as `launchdarkly_pack_info{pack,version}`.
- **Additive changes only within a major version.** A minor version may add metrics, or add a label to a new metric. Renaming or removing a metric or label, changing its unit, or changing what it means requires a new major version.
- A new major version runs alongside the old one for at least one release before the old one is removed.
- Every change is recorded in the pack's `CONTRACT.md` changes table.

## Adding a pack

1. Record real API responses from a test account. Sanitize keys and IDs, then save them under `testdata/`.
2. Write `CONTRACT.md` first, and get it reviewed before writing `pack.yaml`.
3. Write `pack.yaml`. If the response shape is new, add a parser in `internal/exporter` with a golden test.
4. Write `expected.prom` and add the pack to the golden test.
5. Add the pack to `catalog.md`.
