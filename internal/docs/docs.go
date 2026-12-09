// Package docs generates the metric documentation from pack definitions.
//
// Nothing here is hand-written per pack. The pack.yaml fields, the allowed
// label vocabulary and packs.HealthMetrics are the only inputs, so the docs
// describe exactly what the exporter serves.
package docs

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"ld-data-packs/packs"
)

// Example account size used for series estimates. It matches the budget in
// docs/pack-spec.md (50 projects with 4 environments each).
const (
	exampleProjects     = 50
	exampleEnvsPerProj  = 4
	exampleApplications = 100 // applications with usage
	exampleAppEnvs      = 3   // project environments each application is seen in
	exampleProjectKey   = "checkout"
	exampleEnvironment  = "production"
	exampleApplication  = "checkout-web"
	exampleSampleValue  = "12"
	healthPerMetric     = 3 // success, fetch timestamp, sample timestamp
	healthPerPack       = 1 // info
	datadogCustomMetric = "On Datadog, each series is a custom metric."
)

// Catalog is the machine-readable form of the docs, served at /metrics.json.
type Catalog struct {
	Packs  []PackDoc   `json:"packs"`
	Health []HealthDoc `json:"healthMetrics"`
}

type PackDoc struct {
	Name           string         `json:"name"`
	Version        string         `json:"version"`
	Status         string         `json:"status"`
	Description    string         `json:"description"`
	Purpose        string         `json:"purpose"`
	Notice         string         `json:"notice,omitempty"`
	Semantics      []string       `json:"semantics"`
	RequiredAccess string         `json:"requiredAccess"`
	Labels         []LabelDoc     `json:"labels"`
	Metrics        []MetricDoc    `json:"metrics"`
	Cardinality    CardinalityDoc `json:"cardinality"`
	Changes        []ChangeDoc    `json:"changes"`
}

type ChangeDoc struct {
	Version string `json:"version"`
	Change  string `json:"change"`
}

type LabelDoc struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Sources     []string `json:"sources"` // fields in the API response, tried in order
}

type MetricDoc struct {
	Name    string    `json:"name"`
	Type    string    `json:"type"`
	Unit    string    `json:"unit"`
	Help    string    `json:"help"`
	Meaning string    `json:"meaning"`
	Labels  []string  `json:"labels"`
	Source  SourceDoc `json:"source"`
	Example string    `json:"example"`
}

type SourceDoc struct {
	Method     string              `json:"method"`
	Path       string              `json:"path"`
	APIVersion string              `json:"apiVersion"`
	Window     string              `json:"window"`
	Query      map[string][]string `json:"query"`
}

type CardinalityDoc struct {
	Formula  string `json:"formula"`
	Estimate int    `json:"estimate"` // usage series for the example account
	Health   int    `json:"health"`   // health series
	Example  string `json:"example"`
}

type HealthDoc struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Help    string   `json:"help"`
	Meaning string   `json:"meaning"`
	Labels  []string `json:"labels"`
}

// Build assembles the catalog for the given packs.
func Build(ps []packs.Pack) Catalog {
	c := Catalog{}
	for _, p := range ps {
		c.Packs = append(c.Packs, buildPack(p))
	}
	for _, h := range packs.HealthMetrics {
		c.Health = append(c.Health, HealthDoc{Name: h.Name, Type: "gauge", Help: h.Help, Meaning: h.Meaning, Labels: h.Labels})
	}
	return c
}

// JSON renders the catalog for /metrics.json.
func (c Catalog) JSON() ([]byte, error) { return json.MarshalIndent(c, "", "  ") }

func buildPack(p packs.Pack) PackDoc {
	d := PackDoc{
		Name: p.Name, Version: p.Version, Status: p.Status, Description: p.Description,
		Purpose: p.Purpose, Notice: p.Notice, Semantics: p.Semantics, RequiredAccess: p.RequiredAccess,
	}
	for _, c := range p.Changes {
		d.Changes = append(d.Changes, ChangeDoc{Version: c.Version, Change: c.Change})
	}
	sources := map[string][]string{}
	for _, m := range p.Metrics {
		d.Metrics = append(d.Metrics, MetricDoc{
			Name: m.Name, Type: "gauge", Unit: m.Unit, Help: m.Help, Meaning: m.Meaning,
			Labels:  orderedLabels(m),
			Source:  SourceDoc{Method: "GET", Path: m.Path, APIVersion: m.APIVersion, Window: m.Window, Query: m.Query},
			Example: example(m),
		})
		for l, f := range m.Labels {
			for _, field := range packs.LabelFields(f) {
				if !contains(sources[l], field) {
					sources[l] = append(sources[l], field)
				}
			}
		}
	}
	for _, l := range packs.LabelOrder {
		if fs, ok := sources[l]; ok {
			d.Labels = append(d.Labels, LabelDoc{Name: l, Description: packs.LabelDescriptions[l], Sources: fs})
		}
	}
	d.Cardinality = cardinality(p)
	return d
}

// orderedLabels returns the metric's labels in documentation order.
func orderedLabels(m packs.Metric) []string {
	var out []string
	for _, l := range packs.LabelOrder {
		if _, ok := m.Labels[l]; ok {
			out = append(out, l)
		}
	}
	return out
}

// example renders what the metric looks like on /metrics. The exposition
// format sorts labels alphabetically, so the example does too.
func example(m packs.Metric) string {
	var pairs []string
	for _, l := range m.LabelNames() {
		v := exampleProjectKey
		switch l {
		case "environment":
			v = exampleEnvironment
		case "application":
			v = exampleApplication
		}
		pairs = append(pairs, fmt.Sprintf("%s=%q", l, v))
	}
	series := m.Name
	if len(pairs) > 0 {
		series += "{" + strings.Join(pairs, ",") + "}"
	}
	return fmt.Sprintf("# HELP %s %s\n# TYPE %s gauge\n%s %s", m.Name, m.Help, m.Name, series, exampleSampleValue)
}

// scope describes how many series one metric produces, from its label set.
type scope struct {
	text  string
	count int
}

func scopeOf(m packs.Metric) scope {
	_, p := m.Labels["project"]
	_, e := m.Labels["environment"]
	_, a := m.Labels["application"]
	switch {
	case a && p && e:
		return scope{"(application, project, environment combinations with usage this month)", exampleApplications * exampleAppEnvs}
	case a:
		return scope{"(applications with usage this month)", exampleApplications}
	case p && e:
		return scope{"(project, environment pairs with usage this month)", exampleProjects * exampleEnvsPerProj}
	case p:
		return scope{"(projects with usage this month)", exampleProjects}
	case e:
		return scope{"(distinct environment keys with usage this month)", exampleEnvsPerProj}
	}
	return scope{"1", 1}
}

func cardinality(p packs.Pack) CardinalityDoc {
	var order []string
	counts := map[string]int{}
	per := map[string]int{}
	usesApp := false
	for _, m := range p.Metrics {
		s := scopeOf(m)
		if _, ok := counts[s.text]; !ok {
			order = append(order, s.text)
			per[s.text] = s.count
		}
		counts[s.text]++
		if _, ok := m.Labels["application"]; ok {
			usesApp = true
		}
	}
	var terms []string
	total := 0
	for _, t := range order {
		terms = append(terms, fmt.Sprintf("%s × %d", t, counts[t]))
		total += per[t] * counts[t]
	}
	health := healthPerMetric*len(p.Metrics) + healthPerPack
	lhs1, lhs2 := p.Name+" series", "pack health"
	w := max(len(lhs1), len(lhs2))
	formula := fmt.Sprintf("%-*s ≈ %s\n%-*s = %d × %d + %d",
		w, lhs1, strings.Join(terms, " + "), w, lhs2, len(p.Metrics), healthPerMetric, healthPerPack)
	account := fmt.Sprintf("%d projects with %d environments each", exampleProjects, exampleEnvsPerProj)
	if usesApp {
		account += fmt.Sprintf(" and %d applications, each seen in %d project environments", exampleApplications, exampleAppEnvs)
	}
	return CardinalityDoc{
		Formula: formula, Estimate: total, Health: health,
		Example: fmt.Sprintf("For example, %s is about %s %s series plus %d health series. %s",
			account, thousands(total), p.Name, health, datadogCustomMetric),
	}
}

func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// requestParams describes the query every metric of the pack sends, or says
// they differ.
func requestParams(p PackDoc) string {
	first := p.Metrics[0].Source
	same := true
	for _, m := range p.Metrics[1:] {
		if encodeQuery(m.Source.Query) != encodeQuery(first.Query) || m.Source.Window != first.Window {
			same = false
		}
	}
	if !same {
		var b strings.Builder
		b.WriteString("Request parameters differ by metric. Every request sends:\n\n")
		for _, m := range p.Metrics {
			fmt.Fprintf(&b, "- `%s`: `%s`, with %s.\n", m.Name, encodeQuery(m.Source.Query), windowText(m.Source.Window))
		}
		return strings.TrimRight(b.String(), "\n")
	}
	return fmt.Sprintf("Every request uses `%s`, with %s.", encodeQuery(first.Query), windowText(first.Window))
}

func windowText(w string) string {
	if w == packs.WindowMonthToDate {
		return "`from` set to the start of the current UTC month and `to` set to now"
	}
	if _, err := time.ParseDuration(w); err == nil {
		return fmt.Sprintf("`from` set to now minus %s and `to` set to now", w)
	}
	return "`from` and `to` set from the window " + w
}

func encodeQuery(q map[string][]string) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		for _, v := range q[k] {
			parts = append(parts, k+"="+v)
		}
	}
	return strings.Join(parts, "&")
}
