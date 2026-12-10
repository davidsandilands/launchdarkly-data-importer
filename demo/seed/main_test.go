package main

import "testing"

func TestPlanOverlapsAndLeavesSomeUntagged(t *testing.T) {
	vs := Plan(DefaultApps, 1)

	total := 0
	for _, a := range DefaultApps {
		total += a.Contexts
	}
	if got := Distinct(vs); got != total {
		t.Fatalf("distinct contexts = %d, want %d (overlap must reuse keys, not add new ones)", got, total)
	}
	if len(vs) <= total {
		t.Fatalf("visits = %d, want more than %d so applications overlap", len(vs), total)
	}

	untagged := 0
	for _, v := range vs {
		if v.App.ID == "" {
			untagged++
		}
	}
	if untagged == 0 {
		t.Fatal("no untagged visits: the unknown bucket would not appear in the demo")
	}
}

func TestPlanIsDeterministic(t *testing.T) {
	a, b := Plan(DefaultApps, 0.1), Plan(DefaultApps, 0.1)
	if len(a) != len(b) {
		t.Fatal("plan length changed between runs")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("visit %d differs: %v vs %v", i, a[i], b[i])
		}
	}
}

func TestTags(t *testing.T) {
	if got := tags(Contextual{"checkout-web", "2.4.1"}); got != "application-id/checkout-web application-version/2.4.1" {
		t.Fatalf("tags = %q", got)
	}
	if got := tags(Contextual{}); got != "" {
		t.Fatalf("untagged visit must send no tags header, got %q", got)
	}
}
