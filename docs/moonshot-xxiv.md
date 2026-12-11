# Moonshots XXIV: LaunchDarkly Data Connector

Draft launch manifest, shaped like the Project Blueprints page. Paste into a Confluence page in the Technology space (as a child of "Moonshots XXIV Launch Manifests"), label it `moonshots`, and fill the `TODO` lines once they are true. Nothing below claims a result that has not happened.

## Details table

| Field | Value |
|---|---|
| Team Name / Title | LaunchDarkly Data Connector |
| Summary | Getting data out of LaunchDarkly and into the tools customers already run is a hand-built job every time. The Data Connector turns each question into a **data pack**: a declared set of API calls with a documented, versioned set of metrics. Packs ship in portable container images, so you choose the data you need, run one image, and get the metrics with their documentation attached. Usage and chargeback are the first two packs, shown as examples of the pattern. |
| Category | 🪐 Strange New Worlds (Customer Impact) |
| Participants | David Sandilands |
| Needed | A product view on which LaunchDarkly data customers most often need out of the platform, and on whether the beta usage endpoints are a safe base to build on. PS and legal input on how bundles like this could be distributed to customers. Owners for further packs. |
| Mission Debrief | TODO link once written |
| Demo Link | TODO Loom link |
| Project Status | TODO e.g. Awaiting demo recording |

## Problem

LaunchDarkly holds a lot of data customers want in their own tools: usage, adoption, flag hygiene, seats, experiments, change history. Getting any of it out is a repeated, hand-built job. Each team writes its own script, decides for itself what the fields mean, and keeps it running by hand. The result is different every time, and nobody downstream knows what the numbers mean.

### Scenario #1

**Every customer asks how to collect their data, and every answer starts from scratch**

SAs, TAMs and PS are all asked some version of "how do we get this data out of LaunchDarkly?" For each customer and each use case, someone has to work out what to pull, which API calls give it, and how to frame it so it answers the question being asked. Adoption, chargeback and showback each come out differently, and the answer is rebuilt for the next customer, even though most of the work is the same.

### Scenario #2

**The numbers land in Grafana or Datadog and nobody agrees what they mean**

Someone builds a pipeline into the metrics tool. The metric names are made up on the day. There is no page that says what a value means, what unit it is in or what the labels can be. The next person re-learns it. Take billed client-side MAU for chargeback: it counts only the primary context kind, and applications overlap, so adding up the per-application figures does not give the total. That detail lives in someone's head.

### Scenario #3

**A script nobody owns**

The script that pulls data out of LaunchDarkly lives on one laptop. When its author moves on, the dashboard it feeds goes quiet and nobody can tell which API call, or which assumption, to fix.

## Proposal

Add **data packs** and **bundles**.

- A **pack** is one file that says which LaunchDarkly API calls to make and which metrics they produce. Every metric carries its unit, its meaning, its labels and its source call. The pack also carries its purpose, what its figures are not, the access a token needs and a change log.
- A **bundle** is a container image with the packs you chose. Run it with a read-only token and it serves the metrics for Prometheus, along with the documentation for every one of them.
- The metric contract is the product. A pack's docs are generated from the same definition that serves its metrics, so what you read is what you get.

Two packs are built, as proof of the pattern:

- `usage`: month-to-date usage by project and environment.
- `chargeback`: billed client-side MAU by application, ported from the billing viewer's chargeback spec. It includes an `unknown` bucket for traffic with no application id.

Adding a pack means writing one definition file. The same rules apply to every pack: GET-only, a `launchdarkly_` prefix, a small fixed label set, and a stated cardinality. Packs that are good candidates next, using the same recipe: flag hygiene, member and seat adoption, experimentation, and change velocity from the audit log. None of these is built yet.

### How it works

- The exporter is stateless and only makes GET calls to the LaunchDarkly REST API.
- `PACKS=usage,chargeback` chooses what one container serves. `/metrics` has the data. `/docs` and `/metrics.json` describe it. `ld-pack-exporter docs` prints the catalog with no token, and `docs -format reference` prints a one-page table of every metric, its definition and the API call behind it (in the repo as `docs/metric-reference.md`).
- A test fails if a pack's `CONTRACT.md` is out of date, and another fails if a metric is served that the docs do not describe.
- Metrics are gauges. Labels come from a small fixed set (`project`, `environment`, `application`). Each pack's docs estimate its cardinality, because on Datadog every series is a custom metric.
- The image is small (4.5 MB) and runs as a non-root user.

### What I checked against a live account

TODO: edit this list to match what has actually happened before publishing.

- The image builds, and `docker run … docs` prints the full catalog with no token.
- The API token reads the account, and the client-side MAU endpoint accepts `groupBy=sdkAppId`. It rejects `groupBy=applicationId`.
- A seeder sent about 3,800 synthetic client-side visits across four tagged applications plus untagged traffic, and LaunchDarkly accepted all of them.
- The demo runs end to end with no account: the real image, pointed at a fake API that replays fixtures, serves the chargeback and usage metrics.
- TODO: the usage API returning the seeded figures, and the exporter serving them.

### What it does not do

It does not write anything to LaunchDarkly. The demo figures are replayed sample data, not a customer's. Usage and chargeback are showback, not billing, and the contract and invoice remain the source of truth. Only two packs exist, and the chargeback fixtures were hand-built until a real run replaces them. The output is Prometheus only for now.

### How it relates to Applications Hub

Applications Hub puts applications into the LaunchDarkly UI. This is the other direction: it gets application-level data out to the tools a customer already runs. They share the `unknown` bucket idea, and both depend on SDKs setting an `application.id`.

### Code Repo

https://github.com/davidsandilands/launchdarkly-data-importer

### Next steps / where help is needed

- Choose the next packs by asking SAs, TAMs and PS which data customers ask for most.
- Settle how bundles are published: per-bundle images on a registry, with the catalog attached.
- Decide whether the beta usage endpoints are stable enough to build on.
- Decide whether output stays Prometheus-only or also writes files or a warehouse.
- Agree who owns the packs if this goes further.

### Screenshots

TODO: the generated catalog, the metrics output with the `unknown` bucket, and the Grafana dashboard if there is time.

### Dilithium Award cost log (optional)

TODO: tools and models used (and any that were new), total cost in USD, and a one-line quality check against your usual model.
