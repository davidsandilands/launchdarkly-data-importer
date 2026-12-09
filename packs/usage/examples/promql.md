# Usage pack: example PromQL

These queries are examples, not part of the contract. Showback figures are an internal estimate. Your LaunchDarkly invoice is the source of truth.

All values are month-to-date and reset at the start of each UTC month (see [CONTRACT.md](../CONTRACT.md)).

## Adoption

Service connections by project, current month:
```promql
sum by (project) (launchdarkly_usage_service_connections)
```

MAU by environment across all projects:
```promql
sum by (environment) (launchdarkly_usage_mau)
```

Projects with no recorded usage this month. Absent series mean no usage; they are not zeros:
```promql
group by (project) (launchdarkly_project_owner_info)
  unless on (project) launchdarkly_usage_service_connections
```

Previous month's final value. In the first days of a month, the highest value in the last 31 days is last month's closing figure. This needs a month of history, because the exporter cannot backfill:
```promql
max_over_time(launchdarkly_usage_service_connections[31d])
```

## Showback

Two inputs come from you, not LaunchDarkly. [recording-rules.yml](recording-rules.yml) has an example of each:
- `launchdarkly_project_owner_info{project, team}`: the project-to-team mapping
- `showback_rate_per_*`: your internal rate

Service connections by team:
```promql
sum by (team) (
  launchdarkly_usage_service_connections
  * on (project) group_left (team) launchdarkly_project_owner_info
)
```

Cost by team:
```promql
team:launchdarkly_usage_service_connections:sum * scalar(showback_rate_per_service_connection)
```

Usage that no team owns. Check this before you share showback figures:
```promql
sum by (project) (
  launchdarkly_usage_service_connections
  unless on (project) launchdarkly_project_owner_info
)
```

## Health

```promql
# Any metric whose last fetch failed
launchdarkly_pack_fetch_success == 0

# Data older than 36h (LaunchDarkly usage data normally lags by up to a day)
time() - launchdarkly_pack_sample_timestamp_seconds > 36 * 3600
```

## Datadog

Datadog metric queries cannot join one series onto another the way `group_left` does. You can group by `project` directly. The pack does not yet cover team rollups in Datadog; this is listed as an open question in [catalog.md](../../../catalog.md).
