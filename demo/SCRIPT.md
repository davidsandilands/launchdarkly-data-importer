# Demo script: portable images with standard documentation (about 2.5 minutes)

Two ideas to land:
1. **The documentation is standard.** Every metric, what it means and the API call behind it, on one page with the same shape for every pack.
2. **It ships as a portable image.** You choose the packs you need, run one container, and the documentation comes with it.

Usage and chargeback are the example. No token and no account needed.

## Setup (before you record)

```bash
cd ~/code/launchdarkly-data-importer
demo/run.sh
```

Terminal with a large font, and a browser.

## 0:00 The problem (20s, say it over the terminal)

"Every time someone pulls data out of LaunchDarkly, they work out what to pull, which API calls give it and what the numbers mean, then explain it to the customer. That knowledge ends up in a script or someone's head. Usage and chargeback are the example, but the thing to look at is the documentation, and how it travels."

## 0:20 The standard page (50s, browser)

Open: https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md#at-a-glance
"Every metric, its unit, its labels and the exact LaunchDarkly API call behind it, in one table."

Then the chargeback pack, one link per thing you point at (base link is the page above):
- Definitions: https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md#metric-definitions
- API calls and query parameters: https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md#api-calls
- Labels, and where each comes from in the API response: https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md#labels
- What to read before building on it: https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md#read-before-you-build-on-this

"Every pack gets exactly this page: same shape, same fields. It is generated from the file that defines the metrics, so it is the same thing the container serves."

## 1:10 It ships as a portable image (60s, terminal)

```bash
docker image inspect ld-pack-exporter:dev --format 'packs={{index .Config.Labels "io.launchdarkly.packs"}}  size={{.Size}} bytes'
```
"One image, about 4.5 MB, with two packs inside."

```bash
docker run --rm ld-pack-exporter:dev docs -format reference | head -20
```
"The same documentation comes out of the image itself, with no token and no account. You can read what a bundle will give you before you run it."

```bash
docker run --rm -e PACKS=chargeback ld-pack-exporter:dev docs -format catalog | sed -n 5,10p
```
"And you choose the packs. Set PACKS and the same image is a different bundle: here only chargeback, and the documentation shrinks to match."

## 2:10 Run it (25s, terminal)

```bash
docker ps --filter name=ld-demo --format '{{.Image}}  {{.Ports}}  {{.Status}}'
```
```bash
curl -s localhost:9712/metrics | grep 'chargeback_clientside_mau_by_application{'
```
Point at `application="unknown"`: "Usage with no application id is shown, not dropped, and the docs say so. These figures are replayed sample data."

## 2:35 Close (15s)

"Usage and chargeback are just the first two packs. Adoption, flag hygiene, seats and experimentation are the same recipe: a new pack, and the same standard page for free. The code is at github.com/davidsandilands/launchdarkly-data-importer."

## After

```bash
demo/run.sh stop
```
