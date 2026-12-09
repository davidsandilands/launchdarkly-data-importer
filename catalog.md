# Pack catalog

`usage` and `chargeback` are built. The rest are candidates, drawn from a survey of the public LaunchDarkly OpenAPI spec (2026-10-15). Each one needs its own spike against a real account before its contract is written. See [docs/pack-spec.md](docs/pack-spec.md#adding-a-pack).

| Pack | Status | Answers | Source endpoints | Shape and notes |
|---|---|---|---|---|
| **usage** | v1 draft | How much LaunchDarkly does each project and environment use? Showback. | `usage/service-connections`, `total-mau`, `clientside-mau`, `total-contexts`, `experimentation-keys` | `series_by_metadata`. One call covers the whole account. |
| **chargeback** | v1 draft | Which application drives client-side MAU, and how much usage no application claims? Chargeback. | `usage/clientside-mau` grouped by `sdkAppId`, and by `projectId`, `environmentId`, `sdkAppId` | `series_by_metadata`, with the new `application` label. Ported from ld-billing-viewer. Fixtures are hand-built, not recorded. |
| usage-extended | candidate | Data Export, AI and observability consumption | `usage/data-export-events`, `warehouse-export`, `ai-runs`, `observability/*` | Same shape, so it is probably config only. Observability is by project only, with no environment. |
| flag-hygiene | candidate | How healthy is each project's flag inventory? | `flags/{proj}` with `limit=1` and a filter (state, type, `codeReferences.max=0`, `evaluated`), read via `totalCount`. Also `flag-statuses/{proj}/{env}` and Insights `charts/flags/stale` | Needs a new `count_by_filter` shape and a fan-out per project, possibly per environment. Watch the call budget. Counts only, never flag keys. |
| delivery | candidate | DORA-style delivery metrics | `engineering-insights/insights/scores`, `charts/deployments/frequency`, `charts/lead-time`, `charts/releases/frequency` | Beta, and needs Engineering Insights set up. The chart shape `{series[{metadata, data[{x,y}]}]}` needs a parser. The `application` label would need a spec change. |
| change-activity | candidate | How much is changing, where? | `POST auditlog/counts`, scoped by policy to `proj/*:env/*` | POST with a body, so the API rules need an exception. Check it is public or GA before relying on it. |
| ai-configs | candidate | AgentControl adoption, cost and quality | `ai-configs/quick-stats`, `ai-configs/{key}/metrics` | Tokens, cost, latency, errors and satisfaction. Breaking down per config would need a label exception. |
| seats | candidate | Seat use and inactive members | `members` and `teams` with `limit=1` and a filter (`role`, `lastSeen`), via `totalCount` | Counts only, with no member data. Account-wide, so no project or environment labels. |
| experimentation | candidate | Experiment adoption | `projects/{p}/environments/{e}/experiments` counted by `lifecycleState` | Inventory counts only. No public results endpoint was found. |
| sdk-currency | candidate | Are teams on supported SDK and Relay versions? | `usage/sdk-versions/*`, service connections grouped by `sdkName`/`sdkVersion`/`relayVersion` | Needs an `sdk`/`version` label exception with a cardinality limit. |

## Already covered elsewhere (do not duplicate)

- **Relay Proxy metrics.** Relay already exports Prometheus, Datadog and Stackdriver metrics for its own traffic.
- **Flag change events in APM tools.** The Datadog, New Relic, Dynatrace and Honeycomb integrations send change events and markers.
- **Raw evaluation events.** Data Export sends these to warehouses and streams.
- **Inventory ETL.** The Airbyte LaunchDarkly source covers projects, flags, members and the audit log.

## Open questions

- Team rollups for Datadog customers, who cannot use PromQL `group_left`.
- Whether event-shaped data, such as audit entries and deployments sent as logs to Splunk, belongs here. It is out of scope for now: packs are metrics only.
- Running several packs on one token: rate-limit budget and the minimum token permissions.
