# Demo script (2.5 minutes)

Record the terminal (or terminal plus browser). No token and no account needed.

## Before you record
```bash
demo/run.sh            # starts the fake API and the exporter container
```
Open two things: a terminal in the repo, and a browser tab on http://localhost:9712/docs

## Beats

**0:00 The problem (say it, no screen needed, 20s)**
"Getting data out of LaunchDarkly into the tools you already run is hand-built every time: usage, adoption, flag hygiene, seats. Every team writes its own script and nobody agrees what the numbers mean. I'll show the fix with usage and chargeback as the example."

**0:20 One image, packs you choose (20s)**
```bash
docker image inspect ld-pack-exporter:dev --format 'packs={{index .Config.Labels "io.launchdarkly.packs"}} size={{.Size}}'
```
"A pack is one file: API calls in, documented metrics out. A bundle is an image with the packs you choose. This one is 4.5 MB and has two packs, usage and chargeback. Any data question becomes another pack."

**0:40 The docs come with the data (40s)**
```bash
docker run --rm ld-pack-exporter:dev docs -format catalog | head -40
```
Then show http://localhost:9712/docs in the browser: units, meanings, labels, cardinality.
"No token needed to read the catalog. It is generated from the same file that defines the metrics, and a test fails if they drift."

**1:20 The metrics (40s)**
```bash
curl -s localhost:9712/metrics | grep chargeback_clientside_mau_by_application{
```
Point at `application="unknown"`: "Usage with no application id shows up as unknown instead of disappearing."

**2:00 Why it is safe (20s)**
"GET only. Nothing is written to LaunchDarkly. It is showback, not billing, and the docs say so."

**2:20 Close (10s)**
"Usage and chargeback are just the first two packs. Adoption, flag hygiene, seats and experimentation are the same recipe. Code is at github.com/davidsandilands/launchdarkly-data-importer."

## After
```bash
demo/run.sh stop
```
