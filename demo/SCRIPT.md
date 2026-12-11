# Demo script: standard documentation for every metric (about 3 minutes)

The point to land: **every pack ships the same standard documentation, generated from the file that defines it, so it is easy to refer to and cannot drift.** The data is the example. The docs are the product.

No token and no account needed.

## Before you record

```bash
cd ~/code/launchdarkly-data-importer
demo/run.sh
```

Open these in a browser, in this order, as tabs:
1. https://github.com/davidsandilands/launchdarkly-data-importer/blob/main/docs/metric-reference.md (the reference page, rendered)
2. http://localhost:9712/docs

Have a terminal open in the repo, font large.

## Beats

**0:00 The problem (20s, say it over the terminal)**
"Every time someone pulls data out of LaunchDarkly, they have to work out what to pull, which API calls give it, and what the numbers mean, then explain it to the customer. That knowledge ends up in a script or in someone's head. I'm showing usage and chargeback as the example, but what I want you to look at is the documentation."

**0:20 The standard page (50s, browser tab 1)**
Show the reference page.
- At a glance: "Every metric, its unit, its labels and the exact LaunchDarkly API call behind it, in one table."
- Scroll to the chargeback pack. Point at: the definition, then the API calls table with the query parameters, then the labels table with where each label comes from in the API response, then "Read before you build on this".
- "Every pack gets exactly this page. Same shape, same fields. Someone new can answer 'what is this number and where does it come from' without asking me."

**1:10 Where it comes from (20s, terminal)**
```bash
grep -n -A16 "name: launchdarkly_chargeback_clientside_mau_by_application$" packs/chargeback/pack.yaml
```
"This is the whole definition: the API path, the query, the unit and the meaning. The documentation is generated from this. There is no second copy to keep in step."

**1:30 It cannot drift (50s, terminal)**
Change a definition:
```bash
perl -0pi -e 's/unit: monthly active users/unit: users/' packs/chargeback/pack.yaml
```
Run the tests:
```bash
go test ./internal/docs 2>&1 | grep -E "stale|FAIL"
```
"The tests fail. The docs no longer match the definition." Then fix it with one command:
```bash
make docs
```
```bash
go test ./internal/docs 2>&1 | tail -1
```
```bash
git diff --stat
```
"Docs regenerated, tests pass, and the diff shows the documentation changed with the definition." Then put it back:
```bash
git checkout -- packs docs
```

**2:20 What is served matches what is documented (25s, terminal)**
```bash
curl -s localhost:9712/metrics | grep 'chargeback_clientside_mau_by_application{'
```
"A second test checks that every metric, label and help text the container serves appears in the docs. Note `unknown`: usage with no application id is shown, not dropped, and the docs say so."

**2:45 Close (15s)**
"The same docs come out of the image with no token: `docker run … docs -format reference`. Machines can read the same thing as JSON. Usage and chargeback are just the first two packs. Every new pack gets this page for free."

## Rehearsed
Every command above was run end to end, including the drift beat and the revert. After recording:

```bash
demo/run.sh stop
```

If the drift beat leaves anything behind: `git checkout -- packs docs`.
