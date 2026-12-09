# Usage pack: metric contract v1

**Pack:** `usage` · **Contract version:** 1.0.0 · **Status:** draft

This document is the product. Exporter code, dashboards and scrape configs may change. The metric names, types, labels and meanings below do not change within major version 1 (see [pack spec](../../docs/pack-spec.md#versioning)).

## Purpose

Month-to-date LaunchDarkly usage, broken down by project and environment, so customers can track adoption and estimate showback in the metrics tools they already run.

**This is showback, not billing.** The figures come from the LaunchDarkly usage API, which is the data behind the usage pages in the LaunchDarkly UI. Your contract terms, true-ups and invoice are the source of truth.

## Metrics

All usage metrics are **gauges** with the labels `project` and `environment`.

| Metric | Unit | Source (LaunchDarkly API, `LD-API-Version: beta`) | Meaning |
|---|---|---|---|
| `launchdarkly_usage_service_connections` | service connections | `GET /api/v2/usage/service-connections` | Month-to-date service connections. Can be fractional because LaunchDarkly measures connections over time. |
| `launchdarkly_usage_mau` | monthly active users | `GET /api/v2/usage/total-mau` | Month-to-date MAU across all context kinds, client and server side. |
| `launchdarkly_usage_clientside_mau` | monthly active users | `GET /api/v2/usage/clientside-mau` | Month-to-date client-side MAU. |
| `launchdarkly_usage_contexts` | contexts | `GET /api/v2/usage/total-contexts` | Month-to-date unique contexts, all kinds. |
| `launchdarkly_usage_experimentation_keys` | experimentation keys | `GET /api/v2/usage/experimentation-keys` | Month-to-date experimentation keys. |

Every request uses `groupBy=projectId&groupBy=environmentId&aggregationType=month_to_date&granularity=daily`, with `from` set to the start of the current UTC month and `to` set to now.

### Labels

| Label | Value | Source |
|---|---|---|
| `project` | LaunchDarkly project **key** (for example `checkout`) | `metadata[].projectKey` |
| `environment` | LaunchDarkly environment **key** (for example `production`) | `metadata[].environmentKey` |

No other labels are added by the exporter. Your scraper adds its own, such as `job` and `instance`.

### Pack health metrics

These are emitted for every pack, not just this one.

| Metric | Labels | Meaning |
|---|---|---|
| `launchdarkly_pack_info` | `pack`, `version` | Always 1. Shows which contract version is being served. |
| `launchdarkly_pack_fetch_success` | `pack`, `metric` | 1 if the last API fetch for that metric succeeded. On failure the exporter keeps serving the last good values and sets this to 0. |
| `launchdarkly_pack_fetch_timestamp_seconds` | `pack`, `metric` | Unix time of the last successful fetch. |
| `launchdarkly_pack_sample_timestamp_seconds` | `pack`, `metric` | Unix time of the LaunchDarkly data point the values come from: the latest daily row returned. |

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

For example, 40 projects with 3 environments each is about 600 usage series plus 16 health series. On Datadog, each of these is a custom metric.

## Required access

The pack needs a LaunchDarkly API access token that can read account usage. Use a **service token** with a custom role limited to reading usage. Store it as a secret and rotate it on your normal schedule. The exporter only sends GET requests.

## Changes

| Version | Change |
|---|---|
| 1.0.0 | First contract. |
