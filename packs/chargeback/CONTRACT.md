# Chargeback pack: metric contract v1

**Pack:** `chargeback` · **Contract version:** 1.0.0 · **Status:** draft

<!-- Generated from pack.yaml by `ld-pack-exporter docs -format contract`. Do not edit by hand: change pack.yaml and run `make docs`. -->

This document is the product. Exporter code, dashboards and scrape configs may change. The metric names, types, labels and meanings below do not change within major version 1 (see [pack spec](../../docs/pack-spec.md#versioning)).

## Purpose

Month-to-date billed client-side monthly active users (cMAU), attributed to the applications that generated them. Together with the usage pack's per-environment totals, this answers who is driving cMAU, how large each application's share is, and how much usage no application claims (SDKs that do not send `application.id`).

**This is showback, not billing.** Your LaunchDarkly invoice and contract are the source of truth. Do not reconcile these figures to the invoice without reading the semantics below, in particular the overlap between applications.

## Metrics

All chargeback metrics are **gauges**.

| Metric | Unit | Labels | Source (LaunchDarkly API) | Meaning |
|---|---|---|---|---|
| `launchdarkly_chargeback_clientside_mau_by_application` | monthly active users | `application` | `GET /api/v2/usage/clientside-mau` (`LD-API-Version: beta`) | Month-to-date billed client-side MAU (primary context kind) for each application, across all projects and environments. Usage from SDKs that send no `application.id` is under `application="unknown"`. |
| `launchdarkly_chargeback_clientside_mau_by_application_environment` | monthly active users | `project`, `environment`, `application` | `GET /api/v2/usage/clientside-mau` (`LD-API-Version: beta`) | Month-to-date billed client-side MAU for each application within each project environment. Subtract the sum of these from `launchdarkly_usage_clientside_mau` for the same project and environment to find usage no application claims. |

Request parameters differ by metric. Every request sends:

- `launchdarkly_chargeback_clientside_mau_by_application`: `aggregationType=month_to_date&granularity=daily&groupBy=sdkAppId`, with `from` set to the start of the current UTC month and `to` set to now.
- `launchdarkly_chargeback_clientside_mau_by_application_environment`: `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId&groupBy=sdkAppId`, with `from` set to the start of the current UTC month and `to` set to now.

### Labels

| Label | Value | Source |
|---|---|---|
| `project` | LaunchDarkly project **key** (for example `checkout`) | `metadata[].projectKey` |
| `environment` | LaunchDarkly environment **key** (for example `production`) | `metadata[].environmentKey` |
| `application` | Application ID that the SDK sends as `application.id` (for example `checkout-web`), or `unknown` for usage from SDKs that do not send one | `metadata[].sdkAppId` or `metadata[].applicationId` |

No other labels are added by the exporter. Your scraper adds its own, such as `job` and `instance`.

### Example output

What each metric looks like on `/metrics`:

```
# HELP launchdarkly_chargeback_clientside_mau_by_application Month-to-date billed client-side monthly active users by application.
# TYPE launchdarkly_chargeback_clientside_mau_by_application gauge
launchdarkly_chargeback_clientside_mau_by_application{application="checkout-web"} 12

# HELP launchdarkly_chargeback_clientside_mau_by_application_environment Month-to-date billed client-side monthly active users by application, project and environment.
# TYPE launchdarkly_chargeback_clientside_mau_by_application_environment gauge
launchdarkly_chargeback_clientside_mau_by_application_environment{application="checkout-web",environment="production",project="checkout"} 12
```

## Semantics: read before you build on this

1. **Billing view only.** These metrics come from the billed client-side MAU meter, which counts the primary context kind only. They cannot be split by context kind, and they can under-report real usage when another context kind has higher volume than the account's primary kind. A per-context-kind view is not part of this pack yet.
2. **Applications overlap, so do not expect the sum to equal the org total.** The same unique context can be counted under several applications (and several projects). Allocate with `application value / sum of application values`, not against an independent org total, and treat the sum as an upper bound. The example queries do this.
3. **Unattributed usage is labelled `unknown`.** Client-side SDKs that do not send `application.id` land in the API's `Unknown` bucket, and a missing or empty application is reported the same way. Under the agreed chargeback model that usage is charged to the project owner, not absorbed centrally. The gap query in the example PromQL shows where it sits.
4. **Per-environment gap.** Compare `launchdarkly_usage_clientside_mau` (the environment total, from the usage pack) with the sum of `launchdarkly_chargeback_clientside_mau_by_application_environment` for the same project and environment. Both must be read from the same scrape.
5. **Month-to-date, reset at 00:00 UTC on the 1st.** Every value falls back to zero, or disappears, at the start of each month. Do not use `rate()` or `increase()`. For a month's final value, take the last sample before the reset. Agree one snapshot day with your account team before comparing to an invoice, because LaunchDarkly bills on a rolling 30-day window.
6. **Absent means no usage recorded.** An application or environment with no usage this month has no series. The first days of a month can have none.
7. **Grouping depends on your plan.** Grouping by project can collapse to a single row on some plans, in which case the project and environment labels are less useful. Check `launchdarkly_pack_fetch_success` and the series you get on your account.
8. **Stamped at scrape time, with lag.** Values are the latest daily row, recorded with the scrape timestamp, and can trail real time by up to about a day. Use `launchdarkly_pack_sample_timestamp_seconds` to see the day. Responses are cached for `CACHE_TTL`. There is no history before the first scrape.
9. **Not in this version.** The largest-context-kind view (needs one API call per context kind and a new label), service connections by application (needs Relay 8.17.8 or later and SDKs that send `application.id`), and an org-level total are candidates for a later minor version.

## Cardinality

The number of series this pack produces is:

```
chargeback series ≈ (applications with usage this month) × 1 + (application, project, environment combinations with usage this month) × 1
pack health       = 2 × 3 + 1
```

For example, 50 projects with 4 environments each and 100 applications, each seen in 3 project environments is about 400 chargeback series plus 7 health series. On Datadog, each series is a custom metric.

## Required access

The pack needs a LaunchDarkly API access token that can read account usage. Use a **service token** with a custom role limited to reading usage. Store it as a secret and rotate it on your normal schedule. The exporter only sends GET requests. Set `application.id` on every client-side SDK, or most usage will be reported as `unknown`.

## Changes

| Version | Change |
|---|---|
| 1.0.0 | First contract. Fixtures are hand-built from the billing viewer's documented behaviour, not recorded from an account. Verify the application field name before relying on it. |

## Pack health metrics

These are emitted for every pack, not just this one.

| Metric | Labels | Meaning |
|---|---|---|
| `launchdarkly_pack_info` | `pack`, `version` | Always 1. Shows which contract version is being served. |
| `launchdarkly_pack_fetch_success` | `pack`, `metric` | 1 if the last API fetch for that metric succeeded. On failure the exporter keeps serving the last good values and sets this to 0. |
| `launchdarkly_pack_fetch_timestamp_seconds` | `pack`, `metric` | Unix time of the last successful fetch. |
| `launchdarkly_pack_sample_timestamp_seconds` | `pack`, `metric` | Unix time of the LaunchDarkly data point the values come from: the latest daily row returned. |
