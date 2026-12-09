# Chargeback pack: example PromQL

These queries are examples, not part of the contract. Chargeback figures are an internal estimate. Your LaunchDarkly invoice is the source of truth.

All values are month-to-date and reset at the start of each UTC month (see [CONTRACT.md](../CONTRACT.md)). Read the semantics there first, especially the note that applications overlap.

## Application share

Each application's share of client-side MAU. The denominator is the sum of the applications, not an org total, because the same context can be counted under several applications:
```promql
launchdarkly_chargeback_clientside_mau_by_application
  / scalar(sum(launchdarkly_chargeback_clientside_mau_by_application))
```

Your cost allocation: the share times the cMAU line on your invoice. The invoice amount is yours to supply, see [recording-rules.yml](recording-rules.yml):
```promql
launchdarkly_chargeback_clientside_mau_by_application
  / scalar(sum(launchdarkly_chargeback_clientside_mau_by_application))
  * scalar(chargeback_invoice_cmau_amount)
```

## Unattributed usage

Usage no application claims, as a share of all cMAU:
```promql
launchdarkly_chargeback_clientside_mau_by_application{application="unknown"}
  / scalar(sum(launchdarkly_chargeback_clientside_mau_by_application))
```

Gap per project and environment, using the environment total from the usage pack. Both packs must be running:
```promql
launchdarkly_usage_clientside_mau
  - on (project, environment) sum by (project, environment) (
      launchdarkly_chargeback_clientside_mau_by_application_environment{application!="unknown"}
    )
```

Environments whose `unknown` usage is the largest, for the project owners to chase:
```promql
topk(10, launchdarkly_chargeback_clientside_mau_by_application_environment{application="unknown"})
```

Under the agreed model, unattributed usage is charged to the project owner at the same rate as attributed usage, so per-team cost is the sum over that team's projects regardless of application:
```promql
sum by (team) (
  sum by (project) (launchdarkly_chargeback_clientside_mau_by_application_environment)
  * on (project) group_left (team) launchdarkly_project_owner_info
)
```

## Capacity

Month-to-date cMAU against a contracted limit you supply, with the 70% and 90% thresholds from the chargeback spec:
```promql
sum(launchdarkly_chargeback_clientside_mau_by_application) / scalar(chargeback_contracted_cmau) > 0.7
```
This sums applications, so it overstates the org total when applications overlap. For headroom against the contract, use the usage pack's per-environment totals or the LaunchDarkly UI.
