package packs

import (
	"strings"
	"testing"
	"time"
)

// Every embedded pack must pass the spec checks.
func TestEmbeddedPacksValidate(t *testing.T) {
	names := Embedded()
	if len(names) == 0 {
		t.Fatal("no embedded packs")
	}
	if _, err := Load("", names); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejects(t *testing.T) {
	base := func() Pack {
		return Pack{Name: "x", Version: "1.0.0", Status: "draft", Description: "d", Purpose: "p",
			Semantics: []string{"s"}, RequiredAccess: "a", Changes: []Change{{Version: "1.0.0", Change: "first"}},
			Metrics: []Metric{{
				Name: "launchdarkly_x", Help: "h", Unit: "things", Meaning: "m", Path: "/api/v2/usage/x", APIVersion: "beta",
				Window: WindowMonthToDate, Shape: ShapeSeriesByMetadata,
				Labels: map[string]string{"project": "projectKey"},
			}}}
	}
	cases := map[string]func(*Pack){
		"prefix":       func(p *Pack) { p.Metrics[0].Name = "ld_x" },
		"total suffix": func(p *Pack) { p.Metrics[0].Name = "launchdarkly_x_total" },
		"flag label":   func(p *Pack) { p.Metrics[0].Labels["flag"] = "flagKey" },
		"context":      func(p *Pack) { p.Metrics[0].Labels["context"] = "contextKey" },
		"api version":  func(p *Pack) { p.Metrics[0].APIVersion = "latest" },
		"version":      func(p *Pack) { p.Version = "1" },
		"window":       func(p *Pack) { p.Metrics[0].Window = "yesterday" },
		"shape":        func(p *Pack) { p.Metrics[0].Shape = "items" },
		"no unit":      func(p *Pack) { p.Metrics[0].Unit = "" },
		"no meaning":   func(p *Pack) { p.Metrics[0].Meaning = "" },
		"no purpose":   func(p *Pack) { p.Purpose = "" },
		"no semantics": func(p *Pack) { p.Semantics = nil },
		"no access":    func(p *Pack) { p.RequiredAccess = "" },
		"bad status":   func(p *Pack) { p.Status = "beta" },
		"no change":    func(p *Pack) { p.Changes = nil },
		"duplicate":    func(p *Pack) { p.Metrics = append(p.Metrics, p.Metrics[0]) },
	}
	if err := base().Validate(); err != nil {
		t.Fatalf("base pack should be valid: %v", err)
	}
	for name, mutate := range cases {
		p := base()
		mutate(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestFrom(t *testing.T) {
	now := time.Date(2026, 10, 15, 13, 0, 0, 0, time.UTC)
	m := Metric{Window: WindowMonthToDate}
	if got := m.From(now); !got.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("month_to_date: got %v", got)
	}
	m.Window = "48h"
	if got := m.From(now); !got.Equal(now.Add(-48 * time.Hour)) {
		t.Errorf("48h: got %v", got)
	}
}

func TestLoadUnknownField(t *testing.T) {
	_, err := Load(t.TempDir(), []string{"missing"})
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("expected load error, got %v", err)
	}
}
