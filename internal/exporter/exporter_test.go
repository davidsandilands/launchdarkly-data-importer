package exporter

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"

	"ld-data-packs/internal/docs"
	"ld-data-packs/internal/ldapi"
	"ld-data-packs/packs"
)

var fixedNow = time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

// fakeLD serves recorded responses from packs/<pack>/testdata/<endpoint>.json
// and checks every request carries what the real API requires.
func fakeLD(t *testing.T, testdata string, calls *atomic.Int32, fail *atomic.Bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail != nil && fail.Load() {
			http.Error(w, `{"code":"internal"}`, http.StatusInternalServerError)
			return
		}
		if got := r.Header.Get("Authorization"); got != "test-token" {
			t.Errorf("%s: Authorization = %q", r.URL.Path, got)
		}
		if got := r.Header.Get("LD-API-Version"); got != "beta" {
			t.Errorf("%s: LD-API-Version = %q", r.URL.Path, got)
		}
		q := r.URL.Query()
		if q.Get("from") != "1790812800000" || q.Get("to") != "1792065600000" {
			t.Errorf("%s: from=%s to=%s, want start of October to now", r.URL.Path, q.Get("from"), q.Get("to"))
		}
		if g := q["groupBy"]; len(g) != 2 || g[0] != "projectId" || g[1] != "environmentId" {
			t.Errorf("%s: groupBy = %v", r.URL.Path, g)
		}
		b, err := os.ReadFile(filepath.Join(testdata, path.Base(r.URL.Path)+".json"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	}))
}

func newTestExporter(t *testing.T, url string) *Exporter {
	t.Helper()
	ps, err := packs.Load("../../packs", []string{"usage"})
	if err != nil {
		t.Fatal(err)
	}
	e := New(ldapi.New(url, "test-token", "test"), ps, 10*time.Minute, slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.now = func() time.Time { return fixedNow }
	return e
}

func TestUsagePackGolden(t *testing.T) {
	var calls atomic.Int32
	srv := fakeLD(t, "../../packs/usage/testdata", &calls, nil)
	defer srv.Close()
	e := newTestExporter(t, srv.URL)

	want, err := os.Open("../../packs/usage/testdata/expected.prom")
	if err != nil {
		t.Fatal(err)
	}
	defer want.Close()
	if err := testutil.CollectAndCompare(e, want); err != nil {
		t.Fatal(err)
	}

	// A second scrape inside the TTL must not hit the API again.
	before := calls.Load()
	testutil.CollectAndCount(e)
	if calls.Load() != before {
		t.Errorf("cached scrape made %d API calls", calls.Load()-before)
	}
}

func TestServesLastGoodValuesOnFailure(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	srv := fakeLD(t, "../../packs/usage/testdata", &calls, &fail)
	defer srv.Close()
	e := newTestExporter(t, srv.URL)
	testutil.CollectAndCount(e)

	fail.Store(true)
	e.now = func() time.Time { return fixedNow.Add(11 * time.Minute) } // past TTL
	const want = `
# HELP launchdarkly_usage_service_connections Month-to-date service connections reported by the LaunchDarkly usage API, by project and environment.
# TYPE launchdarkly_usage_service_connections gauge
launchdarkly_usage_service_connections{environment="production",project="checkout"} 12
launchdarkly_usage_service_connections{environment="production",project="payments"} 3.25
launchdarkly_usage_service_connections{environment="staging",project="checkout"} 0.5
`
	if err := testutil.CollectAndCompare(e, strings.NewReader(want), "launchdarkly_usage_service_connections"); err != nil {
		t.Fatal(err)
	}
	const wantFail = `
# HELP launchdarkly_pack_fetch_success 1 if the last LaunchDarkly API fetch for this metric succeeded, else 0. Values from the last good fetch are still served on failure.
# TYPE launchdarkly_pack_fetch_success gauge
launchdarkly_pack_fetch_success{metric="launchdarkly_usage_clientside_mau",pack="usage"} 0
launchdarkly_pack_fetch_success{metric="launchdarkly_usage_contexts",pack="usage"} 0
launchdarkly_pack_fetch_success{metric="launchdarkly_usage_experimentation_keys",pack="usage"} 0
launchdarkly_pack_fetch_success{metric="launchdarkly_usage_mau",pack="usage"} 0
launchdarkly_pack_fetch_success{metric="launchdarkly_usage_service_connections",pack="usage"} 0
`
	if err := testutil.CollectAndCompare(e, strings.NewReader(wantFail), "launchdarkly_pack_fetch_success"); err != nil {
		t.Fatal(err)
	}

	// Failed metrics back off instead of retrying on every scrape.
	before := calls.Load()
	testutil.CollectAndCount(e)
	if calls.Load() != before {
		t.Errorf("scrape inside failure backoff made %d API calls", calls.Load()-before)
	}
}

func TestParseSumsCollapsedLabels(t *testing.T) {
	m := packs.Metric{Path: "/x", Labels: map[string]string{"project": "projectKey"}}
	body := []byte(`{"metadata":[{"projectKey":"a","environmentKey":"p"},{"projectKey":"a","environmentKey":"s"}],
		"series":[{"time":1,"0":1,"1":2}]}`)
	got, _, err := parseSeriesByMetadata(body, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].value != 3 || got[0].labels[0] != "a" {
		t.Fatalf("got %+v", got)
	}
}

// Everything the exporter serves must be documented, and everything
// documented must be served. This is what keeps /docs honest.
func TestServedMetricsMatchDocs(t *testing.T) {
	var calls atomic.Int32
	srv := fakeLD(t, "../../packs/usage/testdata", &calls, nil)
	defer srv.Close()
	e := newTestExporter(t, srv.URL)

	ps, err := packs.Load("../../packs", []string{"usage"})
	if err != nil {
		t.Fatal(err)
	}
	type doc struct {
		help   string
		labels []string
	}
	documented := map[string]doc{}
	cat := docs.Build(ps)
	for _, p := range cat.Packs {
		for _, m := range p.Metrics {
			documented[m.Name] = doc{m.Help, m.Labels}
		}
	}
	for _, h := range cat.Health {
		documented[h.Name] = doc{h.Help, h.Labels}
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(e)
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{}
	for _, mf := range families {
		// A metric with no usage has no series (absent means no usage), but the
		// exporter still reports that it fetched it.
		if mf.GetName() == "launchdarkly_pack_fetch_success" {
			for _, m := range mf.Metric {
				for _, l := range m.Label {
					if l.GetName() == "metric" {
						served[l.GetValue()] = true
					}
				}
			}
		}
		d, ok := documented[mf.GetName()]
		if !ok {
			t.Errorf("%s is served but not documented", mf.GetName())
			continue
		}
		served[mf.GetName()] = true
		if mf.GetType() != dto.MetricType_GAUGE {
			t.Errorf("%s: type %v, docs say gauge", mf.GetName(), mf.GetType())
		}
		if mf.GetHelp() != d.help {
			t.Errorf("%s: help %q differs from docs %q", mf.GetName(), mf.GetHelp(), d.help)
		}
		want := map[string]bool{}
		for _, l := range d.labels {
			want[l] = true
		}
		for _, m := range mf.Metric {
			if len(m.Label) != len(want) {
				t.Errorf("%s: %d labels served, %d documented", mf.GetName(), len(m.Label), len(want))
			}
			for _, l := range m.Label {
				if !want[l.GetName()] {
					t.Errorf("%s: label %q is served but not documented", mf.GetName(), l.GetName())
				}
			}
		}
	}
	for name := range documented {
		if !served[name] {
			t.Errorf("%s is documented but was not served", name)
		}
	}
}
