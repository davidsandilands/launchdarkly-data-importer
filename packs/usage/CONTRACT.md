# Usage pack: metric contract v1

**Pack:** `usage` · **Contract version:** 1.0.0 · **Status:** draft

<!-- Generated from pack.yaml by `ld-pack-exporter docs -format contract`. Do not edit by hand: change pack.yaml and run `make docs`. -->

This document is the product. Exporter code, dashboards and scrape configs may change. The metric names, types, labels and meanings below do not change within major version 1 (see [pack spec](../../docs/pack-spec.md#versioning)).

## Purpose

Month-to-date LaunchDarkly usage, broken down by project and environment, so customers can track adoption and estimate showback in the metrics tools they already run.

**This is showback, not billing.** The figures come from the LaunchDarkly usage API, which is the data behind the usage pages in the LaunchDarkly UI. Your contract terms, true-ups and invoice are the source of truth.

## Metrics

All usage metrics are **gauges**.

| Metric | Unit | Labels | Source (LaunchDarkly API) | Meaning |
|---|---|---|---|---|
| `launchdarkly_usage_service_connections` | service connections | `project`, `environment` | `GET /api/v2/usage/service-connections` (`LD-API-Version: beta`) | Month-to-date service connections. Can be fractional because LaunchDarkly measures connections over time. |
| `launchdarkly_usage_mau` | monthly active users | `project`, `environment` | `GET /api/v2/usage/total-mau` (`LD-API-Version: beta`) | Month-to-date MAU across all context kinds, client and server side. |
| `launchdarkly_usage_clientside_mau` | monthly active users | `project`, `environment` | `GET /api/v2/usage/clientside-mau` (`LD-API-Version: beta`) | Month-to-date client-side MAU. |
| `launchdarkly_usage_contexts` | contexts | `project`, `environment` | `GET /api/v2/usage/total-contexts` (`LD-API-Version: beta`) | Month-to-date unique contexts, all kinds. |
| `launchdarkly_usage_experimentation_keys` | experimentation keys | `project`, `environment` | `GET /api/v2/usage/experimentation-keys` (`LD-API-Version: beta`) | Month-to-date experimentation keys. |

Every request uses `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId`, with `from` set to the start of the current UTC month and `to` set to now.

### Labels

| Label | Value | Source |
|---|---|---|
| `project` | LaunchDarkly project **key** (for example `checkout`) | `metadata[].projectKey` |
| `environment` | LaunchDarkly environment **key** (for example `production`) | `metadata[].environmentKey` |

No other labels are added by the exporter. Your scraper adds its own, such as `job` and `instance`.

### Example output

What each metric looks like on `/metrics`:

```
# HELP launchdarkly_usage_service_connections Month-to-date service connections reported by the LaunchDarkly usage API, by project and environment.
# TYPE launchdarkly_usage_service_connections gauge
launchdarkly_usage_service_connections{environment="production",project="checkout"} 12

# HELP launchdarkly_usage_mau Month-to-date monthly active users (all context kinds, client and server side), by project and environment.
# TYPE launchdarkly_usage_mau gauge
launchdarkly_usage_mau{environment="production",project="checkout"} 12

# HELP launchdarkly_usage_clientside_mau Month-to-date client-side monthly active users, by project and environment.
# TYPE launchdarkly_usage_clientside_mau gauge
launchdarkly_usage_clientside_mau{environment="production",project="checkout"} 12

# HELP launchdarkly_usage_contexts Month-to-date unique contexts (all kinds), by project and environment.
# TYPE launchdarkly_usage_contexts gauge
launchdarkly_usage_contexts{environment="production",project="checkout"} 12

# HELP launchdarkly_usage_experimentation_keys Month-to-date experimentation keys, by project and environment.
# TYPE launchdarkly_usage_experimentation_keys gauge
launchdarkly_usage_experimentation_keys{environment="production",project="checkout"} 12
```

## Semantics: read before you build on this

1. **Values are stamped at scrape time.** LaunchDarkly returns one row per day. The exporter serves the latest row's value, and your backend records it with the scrape timestamp, not the day it belongs to. Use `launchdarkly_pack_sample_timestamp_seconds` to see which day you are looking at.
2. **Month-to-date, reset at 00:00 UTC on the 1st.** Every value falls back to zero, or disappears, at the start of each month. Do not use `rate()` or `increase()` on these metrics. For a month's final value, take the last sample before the reset.
3. **Absent means no usage recorded.** If a project or environment had no usage this month, the API returns no row for it, so the series is absent rather than 0. Early on the 1st of the month every usage series can be absent.
4. **Lag.** LaunchDarkly usage data can trail real time by up to about a day.
5. **Freshness.** API responses are cached for `CACHE_TTL` (default 10 minutes), so scraping more often than that only returns the same values.
6. **No history.** Your charts start when the exporter is first scraped. LaunchDarkly keeps usage history, but this pack does not backfill it.
7. **Keys, not names.** If a project or environment is renamed, its key, and so its label, stays the same. If its key changes, it becomes a new series.

## Cardinality

The number of series this pack produces is:

```
usage series ≈ (project, environment pairs with usage this month) × 5
pack health  = 5 × 3 + 1
```

For example, 50 projects with 4 environments each is about 1,000 usage series plus 16 health series. On Datadog, each series is a custom metric.

## Required access

The pack needs a LaunchDarkly API access token that can read account usage. Use a **service token** with a custom role limited to reading usage. Store it as a secret and rotate it on your normal schedule. The exporter only sends GET requests.

## Changes

| Version | Change |
|---|---|
| 1.0.0 | First contract. |

## Pack health metrics

These are emitted for every pack, not just this one.

| Metric | Labels | Meaning |
|---|---|---|
| `launchdarkly_pack_info` | `pack`, `version` | Always 1. Shows which contract version is being served. |
| `launchdarkly_pack_fetch_success` | `pack`, `metric` | 1 if the last API fetch for that metric succeeded. On failure the exporter keeps serving the last good values and sets this to 0. |
| `launchdarkly_pack_fetch_timestamp_seconds` | `pack`, `metric` | Unix time of the last successful fetch. |
| `launchdarkly_pack_sample_timestamp_seconds` | `pack`, `metric` | Unix time of the LaunchDarkly data point the values come from: the latest daily row returned. |
