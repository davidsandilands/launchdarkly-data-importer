# LaunchDarkly Data Connector: metric reference

<!-- Generated from the pack definitions by `ld-pack-exporter docs -format reference`. Do not edit by hand: change a pack.yaml and run `make docs`. -->

Every metric the bundle serves: what it means, what labels it carries and which LaunchDarkly API call produces it. All calls are `GET`. The exporter never writes to LaunchDarkly.

## At a glance

| Pack | Metric | Unit | Labels | LaunchDarkly API call |
|---|---|---|---|---|
| `chargeback` | `launchdarkly_chargeback_clientside_mau_by_application` | monthly active users | `application` | `GET /api/v2/usage/clientside-mau` |
| `chargeback` | `launchdarkly_chargeback_clientside_mau_by_application_environment` | monthly active users | `project`, `environment`, `application` | `GET /api/v2/usage/clientside-mau` |
| `usage` | `launchdarkly_usage_service_connections` | service connections | `project`, `environment` | `GET /api/v2/usage/service-connections` |
| `usage` | `launchdarkly_usage_mau` | monthly active users | `project`, `environment` | `GET /api/v2/usage/total-mau` |
| `usage` | `launchdarkly_usage_clientside_mau` | monthly active users | `project`, `environment` | `GET /api/v2/usage/clientside-mau` |
| `usage` | `launchdarkly_usage_contexts` | contexts | `project`, `environment` | `GET /api/v2/usage/total-contexts` |
| `usage` | `launchdarkly_usage_experimentation_keys` | experimentation keys | `project`, `environment` | `GET /api/v2/usage/experimentation-keys` |

7 metrics across 2 packs, all gauges. Plus the pack health metrics at the end of this page.

## chargeback pack

**Version:** 1.0.0 · **Status:** draft

Month-to-date billed client-side monthly active users (cMAU), attributed to the applications that generated them. Together with the usage pack's per-environment totals, this answers who is driving cMAU, how large each application's share is, and how much usage no application claims (SDKs that do not send `application.id`).

**This is showback, not billing.** Your LaunchDarkly invoice and contract are the source of truth. Do not reconcile these figures to the invoice without reading the semantics below, in particular the overlap between applications.

### Metric definitions

| Metric | Unit | Labels | Definition |
|---|---|---|---|
| `launchdarkly_chargeback_clientside_mau_by_application` | monthly active users | `application` | Month-to-date billed client-side MAU (primary context kind) for each application, across all projects and environments. Usage from SDKs that send no `application.id` is under `application="unknown"`. |
| `launchdarkly_chargeback_clientside_mau_by_application_environment` | monthly active users | `project`, `environment`, `application` | Month-to-date billed client-side MAU for each application within each project environment. Subtract the sum of these from `launchdarkly_usage_clientside_mau` for the same project and environment to find usage no application claims. |

### API calls

All requests send `Authorization: <token>` and `LD-API-Version: beta`.

| Metric | Request | Query parameters | Time window |
|---|---|---|---|
| `launchdarkly_chargeback_clientside_mau_by_application` | `GET /api/v2/usage/clientside-mau` | `aggregationType=month_to_date&granularity=daily&groupBy=sdkAppId` | `from` set to the start of the current UTC month and `to` set to now |
| `launchdarkly_chargeback_clientside_mau_by_application_environment` | `GET /api/v2/usage/clientside-mau` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId&groupBy=sdkAppId` | `from` set to the start of the current UTC month and `to` set to now |

### Labels

| Label | Value | Read from the API response |
|---|---|---|
| `project` | LaunchDarkly project **key** (for example `checkout`) | `metadata[].projectKey` |
| `environment` | LaunchDarkly environment **key** (for example `production`) | `metadata[].environmentKey` |
| `application` | Application ID that the SDK sends as `application.id` (for example `checkout-web`), or `unknown` for usage from SDKs that do not send one | `metadata[].sdkAppId` or `metadata[].applicationId` |

### Read before you build on this

1. **Billing view only.** These metrics come from the billed client-side MAU meter, which counts the primary context kind only. They cannot be split by context kind, and they can under-report real usage when another context kind has higher volume than the account's primary kind. A per-context-kind view is not part of this pack yet.
2. **Applications overlap, so do not expect the sum to equal the org total.** The same unique context can be counted under several applications (and several projects). Allocate with `application value / sum of application values`, not against an independent org total, and treat the sum as an upper bound. The example queries do this.
3. **Unattributed usage is labelled `unknown`.** Client-side SDKs that do not send `application.id` land in the API's `Unknown` bucket, and a missing or empty application is reported the same way. Under the agreed chargeback model that usage is charged to the project owner, not absorbed centrally. The gap query in the example PromQL shows where it sits.
4. **Per-environment gap.** Compare `launchdarkly_usage_clientside_mau` (the environment total, from the usage pack) with the sum of `launchdarkly_chargeback_clientside_mau_by_application_environment` for the same project and environment. Both must be read from the same scrape.
5. **Month-to-date, reset at 00:00 UTC on the 1st.** Every value falls back to zero, or disappears, at the start of each month. Do not use `rate()` or `increase()`. For a month's final value, take the last sample before the reset. Agree one snapshot day with your account team before comparing to an invoice, because LaunchDarkly bills on a rolling 30-day window.
6. **Absent means no usage recorded.** An application or environment with no usage this month has no series. The first days of a month can have none.
7. **Grouping depends on your plan.** Grouping by project can collapse to a single row on some plans, in which case the project and environment labels are less useful. Check `launchdarkly_pack_fetch_success` and the series you get on your account.
8. **Stamped at scrape time, with lag.** Values are the latest daily row, recorded with the scrape timestamp, and can trail real time by up to about a day. Use `launchdarkly_pack_sample_timestamp_seconds` to see the day. Responses are cached for `CACHE_TTL`. There is no history before the first scrape.
9. **Not in this version.** The largest-context-kind view (needs one API call per context kind and a new label), service connections by application (needs Relay 8.17.8 or later and SDKs that send `application.id`), and an org-level total are candidates for a later minor version.

**Token access:** The pack needs a LaunchDarkly API access token that can read account usage. Use a **service token** with a custom role limited to reading usage. Store it as a secret and rotate it on your normal schedule. The exporter only sends GET requests. Set `application.id` on every client-side SDK, or most usage will be reported as `unknown`.

**Series produced:** For example, 50 projects with 4 environments each and 100 applications, each seen in 3 project environments is about 400 chargeback series plus 7 health series. On Datadog, each series is a custom metric. Full detail is in the pack's `CONTRACT.md`.

## usage pack

**Version:** 1.0.0 · **Status:** draft

Month-to-date LaunchDarkly usage, broken down by project and environment, so customers can track adoption and estimate showback in the metrics tools they already run.

**This is showback, not billing.** The figures come from the LaunchDarkly usage API, which is the data behind the usage pages in the LaunchDarkly UI. Your contract terms, true-ups and invoice are the source of truth.

### Metric definitions

| Metric | Unit | Labels | Definition |
|---|---|---|---|
| `launchdarkly_usage_service_connections` | service connections | `project`, `environment` | Month-to-date service connections. Can be fractional because LaunchDarkly measures connections over time. |
| `launchdarkly_usage_mau` | monthly active users | `project`, `environment` | Month-to-date MAU across all context kinds, client and server side. |
| `launchdarkly_usage_clientside_mau` | monthly active users | `project`, `environment` | Month-to-date client-side MAU. |
| `launchdarkly_usage_contexts` | contexts | `project`, `environment` | Month-to-date unique contexts, all kinds. |
| `launchdarkly_usage_experimentation_keys` | experimentation keys | `project`, `environment` | Month-to-date experimentation keys. |

### API calls

All requests send `Authorization: <token>` and `LD-API-Version: beta`.

| Metric | Request | Query parameters | Time window |
|---|---|---|---|
| `launchdarkly_usage_service_connections` | `GET /api/v2/usage/service-connections` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId` | `from` set to the start of the current UTC month and `to` set to now |
| `launchdarkly_usage_mau` | `GET /api/v2/usage/total-mau` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId` | `from` set to the start of the current UTC month and `to` set to now |
| `launchdarkly_usage_clientside_mau` | `GET /api/v2/usage/clientside-mau` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId` | `from` set to the start of the current UTC month and `to` set to now |
| `launchdarkly_usage_contexts` | `GET /api/v2/usage/total-contexts` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId` | `from` set to the start of the current UTC month and `to` set to now |
| `launchdarkly_usage_experimentation_keys` | `GET /api/v2/usage/experimentation-keys` | `aggregationType=month_to_date&granularity=daily&groupBy=projectId&groupBy=environmentId` | `from` set to the start of the current UTC month and `to` set to now |

### Labels

| Label | Value | Read from the API response |
|---|---|---|
| `project` | LaunchDarkly project **key** (for example `checkout`) | `metadata[].projectKey` |
| `environment` | LaunchDarkly environment **key** (for example `production`) | `metadata[].environmentKey` |

### Read before you build on this

1. **Values are stamped at scrape time.** LaunchDarkly returns one row per day. The exporter serves the latest row's value, and your backend records it with the scrape timestamp, not the day it belongs to. Use `launchdarkly_pack_sample_timestamp_seconds` to see which day you are looking at.
2. **Month-to-date, reset at 00:00 UTC on the 1st.** Every value falls back to zero, or disappears, at the start of each month. Do not use `rate()` or `increase()` on these metrics. For a month's final value, take the last sample before the reset.
3. **Absent means no usage recorded.** If a project or environment had no usage this month, the API returns no row for it, so the series is absent rather than 0. Early on the 1st of the month every usage series can be absent.
4. **Lag.** LaunchDarkly usage data can trail real time by up to about a day.
5. **Freshness.** API responses are cached for `CACHE_TTL` (default 10 minutes), so scraping more often than that only returns the same values.
6. **No history.** Your charts start when the exporter is first scraped. LaunchDarkly keeps usage history, but this pack does not backfill it.
7. **Keys, not names.** If a project or environment is renamed, its key, and so its label, stays the same. If its key changes, it becomes a new series.

**Token access:** The pack needs a LaunchDarkly API access token that can read account usage. Use a **service token** with a custom role limited to reading usage. Store it as a secret and rotate it on your normal schedule. The exporter only sends GET requests.

**Series produced:** For example, 50 projects with 4 environments each is about 1,000 usage series plus 16 health series. On Datadog, each series is a custom metric. Full detail is in the pack's `CONTRACT.md`.

## Pack health metrics

Emitted for every pack above. They tell you whether each metric is being fetched and how fresh it is.

| Metric | Labels | Meaning |
|---|---|---|
| `launchdarkly_pack_info` | `pack`, `version` | Always 1. Shows which contract version is being served. |
| `launchdarkly_pack_fetch_success` | `pack`, `metric` | 1 if the last API fetch for that metric succeeded. On failure the exporter keeps serving the last good values and sets this to 0. |
| `launchdarkly_pack_fetch_timestamp_seconds` | `pack`, `metric` | Unix time of the last successful fetch. |
| `launchdarkly_pack_sample_timestamp_seconds` | `pack`, `metric` | Unix time of the LaunchDarkly data point the values come from: the latest daily row returned. |
