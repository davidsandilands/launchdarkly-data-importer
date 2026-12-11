package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ld-data-packs/packs"
)

// Each pack's CONTRACT.md must be exactly what the generator produces from its
// pack.yaml. Run `UPDATE_DOCS=1 go test ./internal/docs` (or `make docs`) to
// regenerate after editing a pack.
func TestContractIsCurrent(t *testing.T) {
	for _, name := range packs.Embedded() {
		ps, err := packs.Load("", []string{name})
		if err != nil {
			t.Fatal(err)
		}
		want := Contract(ps[0])
		file := filepath.Join("..", "..", "packs", name, "CONTRACT.md")
		if os.Getenv("UPDATE_DOCS") != "" {
			if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s is stale: run `make docs` and commit the result", file)
		}
	}
}

func TestBundleDocumentsEverything(t *testing.T) {
	ps, err := packs.Load("", packs.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	md := Bundle(ps)
	js, err := Build(ps).JSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		for _, m := range p.Metrics {
			for name, doc := range map[string]string{"catalog": md, "json": string(js)} {
				if !strings.Contains(doc, m.Name) {
					t.Errorf("%s does not mention %s", name, m.Name)
				}
			}
		}
	}
	for _, h := range packs.HealthMetrics {
		if !strings.Contains(md, h.Name) {
			t.Errorf("catalog does not mention health metric %s", h.Name)
		}
	}
}

func TestCardinalityMatchesSpecBudget(t *testing.T) {
	ps, err := packs.Load("", []string{"usage"})
	if err != nil {
		t.Fatal(err)
	}
	c := cardinality(ps[0])
	// 5 metrics × (50 projects × 4 environments), plus 5×3+1 health series.
	if c.Estimate != 1000 || c.Health != 16 {
		t.Errorf("estimate=%d health=%d, want 1000 and 16", c.Estimate, c.Health)
	}
}

// docs/metric-reference.md is the one-page reference for everything the repo
// ships. It must equal the generator's output. `make docs` regenerates it.
func TestReferenceIsCurrent(t *testing.T) {
	ps, err := packs.Load("", packs.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	want := Reference(ps)
	file := filepath.Join("..", "..", "docs", "metric-reference.md")
	if os.Getenv("UPDATE_DOCS") != "" {
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s is stale: run `make docs` and commit the result", file)
	}
}

func TestReferenceListsEveryMetricAndItsAPICall(t *testing.T) {
	ps, err := packs.Load("", packs.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	md := Reference(ps)
	for _, p := range ps {
		for _, m := range p.Metrics {
			if strings.Count(md, "`"+m.Name+"`") < 3 { // at a glance, definitions, API calls
				t.Errorf("reference lists %s fewer than three times", m.Name)
			}
			if !strings.Contains(md, m.Path) {
				t.Errorf("reference is missing the API path %s", m.Path)
			}
		}
	}
	for _, h := range packs.HealthMetrics {
		if !strings.Contains(md, h.Name) {
			t.Errorf("reference is missing health metric %s", h.Name)
		}
	}
}
