# Moonshots XXIV: LaunchDarkly Data Connector

Draft launch manifest, shaped like the Project Blueprints page. Paste into a Confluence page in the Technology space, label it `moonshots`, and fill the `TODO` lines once they are true. Nothing below claims a result that has not happened.

## Details table

| Field | Value |
|---|---|
| Team Name / Title | LaunchDarkly Data Connector |
| Summary | Customers keep rebuilding the same scripts to get usage and adoption data out of LaunchDarkly and into the tools they already run. The Data Connector packages those API calls as portable container images. You pick the packs you need, run one image, and every metric it serves is documented from the same definition that produces it. |
| Category | 🪐 Strange New Worlds (Customer Impact) |
| Participants | David Sandilands |
| Needed | A product view on whether the beta client-side MAU usage endpoint is a safe base to build on, and on what `sdkAppId` covers. PS and legal input on how a bundle like this could be distributed to customers. Anyone who runs chargeback or showback for a large LaunchDarkly account, to check the metric contract against their real needs. |
| Mission Debrief | TODO link once written |
| Demo Link | TODO Loom link |
| Project Status | TODO e.g. Awaiting demo recording |

## Problem

Getting LaunchDarkly usage data into a customer's own tooling is a repeated, hand-built job. The numbers exist in the usage API, but every team that wants them writes its own script, makes its own choices about what the fields mean, and keeps it running by hand.

### Scenario #1

**A central team is asked to charge LaunchDarkly cost back to the teams that drive it**

A platform team wants to split client-side MAU by application each month. They call the usage API, paste the results into a spreadsheet, and work out each team's share. Next month someone has to remember how. The script lives on one laptop.

### Scenario #2

**The numbers land in Grafana or Datadog, and nobody agrees what they mean**

Someone builds a pipeline that scrapes the usage API into the metrics tool. The metric names are made up on the day. There is no page that says what a value means, what unit it is in, or what the labels can be. The next person re-learns it. For example, billed client-side MAU counts only the primary context kind, and applications overlap, so adding up the per-application figures does not give the total.

### Scenario #3

**An SA or PS engagement needs the same account data every time, gathered a different way every time**

Adoption and showback questions come up on almost every large account. Each one is answered with a fresh set of API calls and a one-off write-up, so the answers are hard to compare and hard to hand over.

## Proposal

Add **data packs** and **bundles**. A pack is one file that maps LaunchDarkly API calls to a versioned set of metrics. A bundle is a container image that carries the packs you chose. You run the image with a read-only token and it serves the metrics for Prometheus, along with the documentation for every one of them.

The prototype has two sides.

1. **Packs, for whoever defines the data.** A pack lists each metric with its unit, its meaning, its labels and the API call behind it. It also lists the purpose, what the figures are not, the access the token needs, and a change log. Two packs exist: `usage` (month-to-date usage by project and environment) and `chargeback` (billed client-side MAU by application, ported from the billing viewer's chargeback spec).
2. **The image, for whoever runs it.** `PACKS=usage,chargeback` chooses what a container serves. `/metrics` has the data. `/docs` and `/metrics.json` describe it. `ld-pack-exporter docs` prints the catalog with no token at all.

### How it works

- The exporter is stateless and only makes GET calls to the LaunchDarkly REST API.
- The documentation is generated from the pack definition, not written beside it. A test fails if `CONTRACT.md` is out of date, and another fails if a metric is served that the docs do not describe.
- Metrics are gauges with a `launchdarkly_` prefix. Labels come from a small fixed set (`project`, `environment`, `application`), and the cardinality of each pack is estimated in its docs, because on Datadog each series is a custom metric.
- Usage with no application id is reported as `application="unknown"`, so unattributed usage shows up instead of disappearing.
- The image is small (4.5 MB) and runs as a non-root user.

### What I checked against a live account

TODO: edit this list to match what has actually happened before publishing.

- The image builds and `docker run … docs` prints the full catalog with no token.
- The API token reads the account, and the client-side MAU endpoint accepts `groupBy=sdkAppId`. It rejects `groupBy=applicationId`.
- A seeder sent about 3,800 synthetic client-side visits across four tagged applications plus untagged traffic, and LaunchDarkly accepted all of them.
- TODO: the usage API returning those figures, and the exporter serving them.

### What it does not do

It is showback, not billing. The figures come from the usage API, and your contract and invoice are the source of truth. It does not write anything to LaunchDarkly. The chargeback pack covers client-side MAU only, so service connections by application and an organisation-level total are still to do. The chargeback fixtures were hand-built until a real run replaces them. The output is Prometheus only for now.

### How it relates to Applications Hub

Applications Hub puts applications into the LaunchDarkly UI. This does the other half: it gets application-level usage out to the tools a customer already runs. They share the same `unknown` bucket idea, and both depend on SDKs setting an `application.id`.

### Code Repo

https://github.com/davidsandilands/launchdarkly-data-importer

### Next steps / where help is needed

- Decide whether the beta client-side MAU endpoint is stable enough to build on.
- Settle how bundles are published: per-bundle images on a registry, with the catalog attached.
- Add adoption packs (flag hygiene, seats, experimentation) using the same contract rules.
- Decide whether output stays Prometheus-only or also writes files or a warehouse.
- Agree who owns the packs if this goes further.

### Screenshots

TODO: the generated catalog, the Grafana chargeback dashboard, and the `unknown` bucket.

### Dilithium Award cost log (optional)

TODO: tools and models used (and any that were new), total cost in USD, and a one-line quality check against your usual model.
