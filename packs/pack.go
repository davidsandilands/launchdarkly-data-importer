// Package packs loads and validates data pack definitions.
//
// A pack maps LaunchDarkly REST API responses onto a versioned Prometheus
// metric contract. The rules enforced here are the ones in docs/pack-spec.md.
package packs

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed */pack.yaml
var embedded embed.FS

const MetricPrefix = "launchdarkly_"

// AllowedLabels is the full label vocabulary a pack metric may use.
// Flag keys, context keys and member identities are never labels.
var AllowedLabels = map[string]bool{"project": true, "environment": true, "application": true}

// LabelOrder is the order labels are documented in.
var LabelOrder = []string{"project", "environment", "application"}

// LabelDescriptions says what each allowed label's value is. Generated docs
// use these, so a label means the same thing in every pack.
var LabelDescriptions = map[string]string{
	"project":     "LaunchDarkly project **key** (for example `checkout`)",
	"environment": "LaunchDarkly environment **key** (for example `production`)",
	"application": "Application ID that the SDK sends as `application.id` (for example `checkout-web`), or `unknown` for usage from SDKs that do not send one",
}

// UnknownValue is the label value used when the API reports no application.
const UnknownValue = "unknown"

// LabelFields splits a label's source field into the candidate response fields
// to try, in order. "sdkAppId|applicationId" means sdkAppId, else applicationId.
func LabelFields(source string) []string { return strings.Split(source, "|") }

// Statuses a pack may declare.
var statuses = map[string]bool{"draft": true, "stable": true}

// ShapeSeriesByMetadata is the usage API shape: series is a list of rows keyed
// by "time" plus one column per group ("0", "1", ...), and metadata[i]
// describes column i.
const ShapeSeriesByMetadata = "series_by_metadata"

// WindowMonthToDate requests data from the start of the current UTC month.
const WindowMonthToDate = "month_to_date"

// Pack is one data pack. Everything the generated metric documentation says
// comes from these fields, so the docs cannot drift from the definition.
type Pack struct {
	Name           string   `yaml:"name"`
	Version        string   `yaml:"version"`
	Status         string   `yaml:"status"`
	Description    string   `yaml:"description"`
	Purpose        string   `yaml:"purpose"`        // what the pack is for, one paragraph
	Notice         string   `yaml:"notice"`         // optional caveat shown under the purpose (markdown)
	Semantics      []string `yaml:"semantics"`      // how to read the values (markdown, one item each)
	RequiredAccess string   `yaml:"requiredAccess"` // token and role guidance (markdown)
	Changes        []Change `yaml:"changes"`
	Metrics        []Metric `yaml:"metrics"`
}

// Change is one row of a pack's version history.
type Change struct {
	Version string `yaml:"version"`
	Change  string `yaml:"change"`
}

type Metric struct {
	Name       string              `yaml:"name"`
	Help       string              `yaml:"help"`    // short; becomes # HELP
	Unit       string              `yaml:"unit"`    // what one unit of the value is, for example "contexts"
	Meaning    string              `yaml:"meaning"` // full explanation for the docs
	Path       string              `yaml:"path"`
	APIVersion string              `yaml:"apiVersion"`
	Window     string              `yaml:"window"`
	Query      map[string][]string `yaml:"query"`
	Shape      string              `yaml:"shape"`
	Labels     map[string]string   `yaml:"labels"`
}

// LabelNames returns the metric's label names in a stable order.
func (m Metric) LabelNames() []string {
	names := make([]string, 0, len(m.Labels))
	for n := range m.Labels {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// From returns the start of the request window for the given time.
func (m Metric) From(now time.Time) time.Time {
	if m.Window == WindowMonthToDate {
		now = now.UTC()
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	d, _ := time.ParseDuration(m.Window) // validated on load
	return now.Add(-d)
}

var (
	nameRe    = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	versionRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	apiVerRe  = regexp.MustCompile(`^(beta|\d{8})$`)
)

func (p Pack) Validate() error {
	if !nameRe.MatchString(p.Name) {
		return fmt.Errorf("pack name %q must match %s", p.Name, nameRe)
	}
	if !versionRe.MatchString(p.Version) {
		return fmt.Errorf("pack %s: version %q must be semver MAJOR.MINOR.PATCH", p.Name, p.Version)
	}
	if !statuses[p.Status] {
		return fmt.Errorf("pack %s: status %q must be draft or stable", p.Name, p.Status)
	}
	switch {
	case p.Description == "":
		return fmt.Errorf("pack %s: description is required", p.Name)
	case p.Purpose == "":
		return fmt.Errorf("pack %s: purpose is required", p.Name)
	case len(p.Semantics) == 0:
		return fmt.Errorf("pack %s: semantics is required (how values reset, what absent means, lag)", p.Name)
	case p.RequiredAccess == "":
		return fmt.Errorf("pack %s: requiredAccess is required", p.Name)
	}
	hasCurrent := false
	for _, c := range p.Changes {
		if !versionRe.MatchString(c.Version) || c.Change == "" {
			return fmt.Errorf("pack %s: each change needs a semver version and a description", p.Name)
		}
		hasCurrent = hasCurrent || c.Version == p.Version
	}
	if !hasCurrent {
		return fmt.Errorf("pack %s: changes has no entry for the current version %s", p.Name, p.Version)
	}
	if len(p.Metrics) == 0 {
		return fmt.Errorf("pack %s: no metrics", p.Name)
	}
	seen := map[string]bool{}
	for _, m := range p.Metrics {
		if err := m.validate(); err != nil {
			return fmt.Errorf("pack %s: metric %s: %w", p.Name, m.Name, err)
		}
		if seen[m.Name] {
			return fmt.Errorf("pack %s: duplicate metric %s", p.Name, m.Name)
		}
		seen[m.Name] = true
	}
	return nil
}

func (m Metric) validate() error {
	switch {
	case !strings.HasPrefix(m.Name, MetricPrefix) || !nameRe.MatchString(m.Name):
		return fmt.Errorf("name must be snake_case and start with %q", MetricPrefix)
	case strings.HasSuffix(m.Name, "_total"):
		return fmt.Errorf("pack metrics are gauges; the _total suffix is reserved for counters")
	case m.Help == "":
		return fmt.Errorf("help is required")
	case m.Unit == "":
		return fmt.Errorf("unit is required")
	case m.Meaning == "":
		return fmt.Errorf("meaning is required")
	case !strings.HasPrefix(m.Path, "/api/v2/"):
		return fmt.Errorf("path must start with /api/v2/")
	case !apiVerRe.MatchString(m.APIVersion):
		return fmt.Errorf("apiVersion %q must be \"beta\" or a dated version like 20240415", m.APIVersion)
	case m.Shape != ShapeSeriesByMetadata:
		return fmt.Errorf("unsupported shape %q", m.Shape)
	}
	if m.Window != WindowMonthToDate {
		if d, err := time.ParseDuration(m.Window); err != nil || d <= 0 {
			return fmt.Errorf("window %q must be %q or a positive duration", m.Window, WindowMonthToDate)
		}
	}
	for l, field := range m.Labels {
		if !AllowedLabels[l] {
			return fmt.Errorf("label %q is not in the allowed set (project, environment)", l)
		}
		for _, f := range LabelFields(field) {
			if f == "" {
				return fmt.Errorf("label %q has an empty source field", l)
			}
		}
	}
	return nil
}

// Load reads the named packs. If dir is empty the packs embedded in the binary
// are used; otherwise dir/<name>/pack.yaml is read from disk.
func Load(dir string, names []string) ([]Pack, error) {
	var fsys fs.FS = embedded
	if dir != "" {
		fsys = os.DirFS(dir)
	}
	out := make([]Pack, 0, len(names))
	for _, n := range names {
		b, err := fs.ReadFile(fsys, filepath.ToSlash(filepath.Join(n, "pack.yaml")))
		if err != nil {
			return nil, fmt.Errorf("load pack %s: %w", n, err)
		}
		var p Pack
		dec := yaml.NewDecoder(strings.NewReader(string(b)))
		dec.KnownFields(true)
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("parse pack %s: %w", n, err)
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// Embedded lists the pack names compiled into the binary.
func Embedded() []string {
	entries, _ := fs.ReadDir(embedded, ".")
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}
