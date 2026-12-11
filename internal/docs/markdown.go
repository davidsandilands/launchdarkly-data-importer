package docs

import (
	"fmt"
	"strconv"
	"strings"

	"ld-data-packs/packs"
)

// Contract renders one pack's CONTRACT.md. The file in the repo must equal
// this output; a test fails if it does not.
func Contract(p packs.Pack) string {
	d := buildPack(p)
	major := strings.SplitN(d.Version, ".", 2)[0]
	var b strings.Builder
	fmt.Fprintf(&b, "# %s pack: metric contract v%s\n\n", titleCase(d.Name), major)
	fmt.Fprintf(&b, "**Pack:** `%s` · **Contract version:** %s · **Status:** %s\n\n", d.Name, d.Version, d.Status)
	fmt.Fprintf(&b, "<!-- Generated from pack.yaml by `ld-pack-exporter docs -format contract`. Do not edit by hand: change pack.yaml and run `make docs`. -->\n\n")
	fmt.Fprintf(&b, "This document is the product. Exporter code, dashboards and scrape configs may change. The metric names, types, labels and meanings below do not change within major version %s (see [pack spec](../../docs/pack-spec.md#versioning)).\n\n", major)
	writePack(&b, d, 2)
	fmt.Fprintf(&b, "\n## Pack health metrics\n\nThese are emitted for every pack, not just this one.\n\n")
	writeHealth(&b, buildHealth())
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// Bundle renders the catalog for everything one container serves, for /docs
// and `ld-pack-exporter docs`.
func Bundle(ps []packs.Pack) string {
	c := Build(ps)
	var b strings.Builder
	b.WriteString("# LaunchDarkly metric catalog\n\n")
	b.WriteString("Every metric this container serves, with its type, unit, labels, source API call and meaning. Generated from the pack definitions the exporter is running, so it matches `/metrics` exactly.\n\n")
	b.WriteString("| Pack | Version | Status | Metrics | Estimated series (example account, see Cardinality) |\n|---|---|---|---|---|\n")
	total := 0
	for _, p := range c.Packs {
		est := p.Cardinality.Estimate + p.Cardinality.Health
		total += est
		fmt.Fprintf(&b, "| [`%s`](#%s-pack) | %s | %s | %d | %s |\n", p.Name, p.Name, p.Version, p.Status, len(p.Metrics), thousands(est))
	}
	fmt.Fprintf(&b, "\nTotal for this container: about %s series. %s\n", thousands(total), datadogCustomMetric)
	for _, p := range c.Packs {
		fmt.Fprintf(&b, "\n## %s pack\n\n", p.Name)
		fmt.Fprintf(&b, "**Version:** %s · **Status:** %s · %s\n\n", p.Version, p.Status, p.Description)
		writePack(&b, p, 3)
	}
	b.WriteString("\n## Pack health metrics\n\nEmitted for every pack above.\n\n")
	writeHealth(&b, c.Health)
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func buildHealth() []HealthDoc {
	var out []HealthDoc
	for _, h := range packs.HealthMetrics {
		out = append(out, HealthDoc{Name: h.Name, Type: "gauge", Help: h.Help, Meaning: h.Meaning, Labels: h.Labels})
	}
	return out
}

// writePack writes the sections of one pack. level is the heading level of
// the pack's top sections.
func writePack(b *strings.Builder, p PackDoc, level int) {
	h := strings.Repeat("#", level)
	sub := strings.Repeat("#", level+1)

	fmt.Fprintf(b, "%s Purpose\n\n%s\n\n", h, p.Purpose)
	if p.Notice != "" {
		fmt.Fprintf(b, "%s\n\n", p.Notice)
	}

	fmt.Fprintf(b, "%s Metrics\n\n", h)
	fmt.Fprintf(b, "%s\n\n", gaugeSentence(p))
	b.WriteString("| Metric | Unit | Labels | Source (LaunchDarkly API) | Meaning |\n|---|---|---|---|---|\n")
	for _, m := range p.Metrics {
		ls := make([]string, len(m.Labels))
		for i, l := range m.Labels {
			ls[i] = "`" + l + "`"
		}
		fmt.Fprintf(b, "| `%s` | %s | %s | `%s %s` (`LD-API-Version: %s`) | %s |\n",
			m.Name, m.Unit, strings.Join(ls, ", "), m.Source.Method, m.Source.Path, m.Source.APIVersion, m.Meaning)
	}
	fmt.Fprintf(b, "\n%s\n\n", requestParams(p))

	fmt.Fprintf(b, "%s Labels\n\n| Label | Value | Source |\n|---|---|---|\n", sub)
	for _, l := range p.Labels {
		src := make([]string, len(l.Sources))
		for i, f := range l.Sources {
			src[i] = "`metadata[]." + f + "`"
		}
		fmt.Fprintf(b, "| `%s` | %s | %s |\n", l.Name, l.Description, strings.Join(src, " or "))
	}
	b.WriteString("\nNo other labels are added by the exporter. Your scraper adds its own, such as `job` and `instance`.\n\n")

	fmt.Fprintf(b, "%s Example output\n\nWhat each metric looks like on `/metrics`:\n\n```\n", sub)
	for i, m := range p.Metrics {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(m.Example + "\n")
	}
	b.WriteString("```\n\n")

	fmt.Fprintf(b, "%s Semantics: read before you build on this\n\n", h)
	for i, s := range p.Semantics {
		fmt.Fprintf(b, "%s. %s\n", strconv.Itoa(i+1), s)
	}

	fmt.Fprintf(b, "\n%s Cardinality\n\nThe number of series this pack produces is:\n\n```\n%s\n```\n\n%s\n\n", h, p.Cardinality.Formula, p.Cardinality.Example)

	fmt.Fprintf(b, "%s Required access\n\n%s\n\n", h, p.RequiredAccess)

	fmt.Fprintf(b, "%s Changes\n\n| Version | Change |\n|---|---|\n", h)
	for _, c := range p.Changes {
		fmt.Fprintf(b, "| %s | %s |\n", c.Version, c.Change)
	}
}

func writeHealth(b *strings.Builder, hs []HealthDoc) {
	b.WriteString("| Metric | Labels | Meaning |\n|---|---|---|\n")
	for _, h := range hs {
		ls := make([]string, len(h.Labels))
		for i, l := range h.Labels {
			ls[i] = "`" + l + "`"
		}
		fmt.Fprintf(b, "| `%s` | %s | %s |\n", h.Name, strings.Join(ls, ", "), h.Meaning)
	}
}

// gaugeSentence states the metric type. Labels are per metric, in the table.
func gaugeSentence(p PackDoc) string {
	return fmt.Sprintf("All %s metrics are **gauges**.", p.Name)
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Reference renders the one-page metric reference: every metric, its
// definition and the API call behind it, as tables. It is the page to read, or
// paste into a wiki, when you want the whole bundle at a glance. The file in
// the repo (docs/metric-reference.md) must equal this output for the packs the
// repo ships; a test fails if it does not.
func Reference(ps []packs.Pack) string {
	c := Build(ps)
	var b strings.Builder
	b.WriteString("# LaunchDarkly Data Connector: metric reference\n\n")
	b.WriteString("<!-- Generated from the pack definitions by `ld-pack-exporter docs -format reference`. Do not edit by hand: change a pack.yaml and run `make docs`. -->\n\n")
	b.WriteString("Every metric the bundle serves: what it means, what labels it carries and which LaunchDarkly API call produces it. All calls are `GET`. The exporter never writes to LaunchDarkly.\n\n")

	b.WriteString("## At a glance\n\n")
	b.WriteString("| Pack | Metric | Unit | Labels | LaunchDarkly API call |\n|---|---|---|---|---|\n")
	n := 0
	for _, p := range c.Packs {
		for _, m := range p.Metrics {
			n++
			fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | `%s %s` |\n", p.Name, m.Name, m.Unit, labelList(m.Labels), m.Source.Method, m.Source.Path)
		}
	}
	fmt.Fprintf(&b, "\n%d metrics across %d packs, all gauges. Plus the pack health metrics at the end of this page.\n", n, len(c.Packs))

	for _, p := range c.Packs {
		fmt.Fprintf(&b, "\n## %s pack\n\n", p.Name)
		fmt.Fprintf(&b, "**Version:** %s · **Status:** %s\n\n%s\n\n", p.Version, p.Status, p.Purpose)
		if p.Notice != "" {
			fmt.Fprintf(&b, "%s\n\n", p.Notice)
		}

		b.WriteString("### Metric definitions\n\n| Metric | Unit | Labels | Definition |\n|---|---|---|---|\n")
		for _, m := range p.Metrics {
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", m.Name, m.Unit, labelList(m.Labels), m.Meaning)
		}

		b.WriteString("\n### API calls\n\n")
		fmt.Fprintf(&b, "All requests send `Authorization: <token>` and `LD-API-Version: %s`.\n\n", p.Metrics[0].Source.APIVersion)
		b.WriteString("| Metric | Request | Query parameters | Time window |\n|---|---|---|---|\n")
		for _, m := range p.Metrics {
			fmt.Fprintf(&b, "| `%s` | `%s %s` | `%s` | %s |\n", m.Name, m.Source.Method, m.Source.Path, encodeQuery(m.Source.Query), windowText(m.Source.Window))
		}

		b.WriteString("\n### Labels\n\n| Label | Value | Read from the API response |\n|---|---|---|\n")
		for _, l := range p.Labels {
			src := make([]string, len(l.Sources))
			for i, f := range l.Sources {
				src[i] = "`metadata[]." + f + "`"
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", l.Name, l.Description, strings.Join(src, " or "))
		}

		b.WriteString("\n### Read before you build on this\n\n")
		for i, s := range p.Semantics {
			fmt.Fprintf(&b, "%s. %s\n", strconv.Itoa(i+1), s)
		}
		fmt.Fprintf(&b, "\n**Token access:** %s\n", p.RequiredAccess)
		fmt.Fprintf(&b, "\n**Series produced:** %s Full detail is in the pack's `CONTRACT.md`.\n", p.Cardinality.Example)
	}

	b.WriteString("\n## Pack health metrics\n\nEmitted for every pack above. They tell you whether each metric is being fetched and how fresh it is.\n\n")
	writeHealth(&b, c.Health)
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func labelList(ls []string) string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = "`" + l + "`"
	}
	return strings.Join(out, ", ")
}
