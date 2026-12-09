// Package exporter turns pack definitions into a Prometheus collector.
//
// It holds no state beyond an in-memory cache of the last successful fetch per
// metric, so many scrapers (or HA Prometheus pairs) do not multiply API calls.
package exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"ld-data-packs/internal/ldapi"
	"ld-data-packs/packs"
)

// failureBackoff is how long to wait before retrying a metric whose last fetch
// failed. Successful fetches are cached for the configured TTL.
const failureBackoff = time.Minute

// Health descriptors come from packs.HealthMetrics, which the generated docs
// also read.
var (
	packInfoDesc   = healthDesc("launchdarkly_pack_info")
	successDesc    = healthDesc("launchdarkly_pack_fetch_success")
	fetchTimeDesc  = healthDesc("launchdarkly_pack_fetch_timestamp_seconds")
	sampleTimeDesc = healthDesc("launchdarkly_pack_sample_timestamp_seconds")
)

func healthDesc(name string) *prometheus.Desc {
	for _, h := range packs.HealthMetrics {
		if h.Name == name {
			return prometheus.NewDesc(h.Name, h.Help, h.Labels, nil)
		}
	}
	panic("unknown health metric " + name)
}

type Exporter struct {
	client *ldapi.Client
	packs  []packs.Pack
	ttl    time.Duration
	now    func() time.Time
	log    *slog.Logger

	mu    sync.Mutex
	cache map[string]*entry
}

type entry struct {
	desc       *prometheus.Desc
	samples    []sample
	sampleTime time.Time
	fetched    time.Time // last successful fetch
	attempted  time.Time
	ok         bool
}

type sample struct {
	labels []string
	value  float64
}

func New(client *ldapi.Client, ps []packs.Pack, ttl time.Duration, log *slog.Logger) *Exporter {
	e := &Exporter{client: client, packs: ps, ttl: ttl, now: time.Now, log: log, cache: map[string]*entry{}}
	for _, p := range ps {
		for _, m := range p.Metrics {
			e.cache[key(p, m)] = &entry{desc: prometheus.NewDesc(m.Name, m.Help, m.LabelNames(), nil)}
		}
	}
	return e
}

func key(p packs.Pack, m packs.Metric) string { return p.Name + "/" + m.Name }

func (e *Exporter) Describe(ch chan<- *prometheus.Desc) {
	ch <- packInfoDesc
	ch <- successDesc
	ch <- fetchTimeDesc
	ch <- sampleTimeDesc
	for _, en := range e.cache {
		ch <- en.desc
	}
}

func (e *Exporter) Collect(ch chan<- prometheus.Metric) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()

	for _, p := range e.packs {
		ch <- prometheus.MustNewConstMetric(packInfoDesc, prometheus.GaugeValue, 1, p.Name, p.Version)
		for _, m := range p.Metrics {
			en := e.cache[key(p, m)]
			e.refresh(ctx, p, m, en)

			ch <- prometheus.MustNewConstMetric(successDesc, prometheus.GaugeValue, b2f(en.ok), p.Name, m.Name)
			if en.fetched.IsZero() {
				continue
			}
			ch <- prometheus.MustNewConstMetric(fetchTimeDesc, prometheus.GaugeValue, unix(en.fetched), p.Name, m.Name)
			if !en.sampleTime.IsZero() {
				ch <- prometheus.MustNewConstMetric(sampleTimeDesc, prometheus.GaugeValue, unix(en.sampleTime), p.Name, m.Name)
			}
			for _, s := range en.samples {
				ch <- prometheus.MustNewConstMetric(en.desc, prometheus.GaugeValue, s.value, s.labels...)
			}
		}
	}
}

func (e *Exporter) refresh(ctx context.Context, p packs.Pack, m packs.Metric, en *entry) {
	now := e.now()
	if en.ok && now.Sub(en.fetched) < e.ttl {
		return
	}
	if !en.ok && !en.attempted.IsZero() && now.Sub(en.attempted) < failureBackoff {
		return
	}
	en.attempted = now

	q := url.Values{}
	for k, vs := range m.Query {
		q[k] = append([]string(nil), vs...)
	}
	q.Set("from", strconv.FormatInt(m.From(now).UnixMilli(), 10))
	q.Set("to", strconv.FormatInt(now.UnixMilli(), 10))

	body, err := e.client.Get(ctx, m.Path, m.APIVersion, q)
	if err == nil {
		var samples []sample
		var ts time.Time
		samples, ts, err = parseSeriesByMetadata(body, m)
		if err == nil {
			en.samples, en.sampleTime, en.fetched, en.ok = samples, ts, now, true
			return
		}
	}
	en.ok = false
	e.log.Warn("fetch failed", "pack", p.Name, "metric", m.Name, "err", err)
}

type seriesResponse struct {
	Metadata []map[string]any             `json:"metadata"`
	Series   []map[string]json.RawMessage `json:"series"`
}

// parseSeriesByMetadata returns one sample per metadata entry, taken from the
// latest row in series. Columns are keyed by the metadata index ("0", "1", ...).
// Groups with the same label values are summed, so a metric may expose fewer
// labels than the API groups by.
func parseSeriesByMetadata(body []byte, m packs.Metric) ([]sample, time.Time, error) {
	var r seriesResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, time.Time{}, fmt.Errorf("decode %s: %w", m.Path, err)
	}
	if len(r.Series) == 0 {
		return nil, time.Time{}, nil
	}

	latest, latestMs := r.Series[0], int64(-1)
	for _, row := range r.Series {
		var t float64
		if err := json.Unmarshal(row["time"], &t); err != nil {
			return nil, time.Time{}, fmt.Errorf("decode %s: row without numeric time", m.Path)
		}
		if int64(t) > latestMs {
			latest, latestMs = row, int64(t)
		}
	}

	names := m.LabelNames()
	sums := map[string]*sample{}
	for i, md := range r.Metadata {
		raw, ok := latest[strconv.Itoa(i)]
		if !ok {
			continue
		}
		var v *float64
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, time.Time{}, fmt.Errorf("decode %s: column %d: %w", m.Path, i, err)
		}
		if v == nil {
			continue
		}
		labels := make([]string, len(names))
		for j, n := range names {
			labels[j] = labelValue(md, n, m.Labels[n])
		}
		k := fmt.Sprint(labels)
		if s, ok := sums[k]; ok {
			s.value += *v
		} else {
			sums[k] = &sample{labels: labels, value: *v}
		}
	}

	out := make([]sample, 0, len(sums))
	for _, s := range sums {
		out = append(out, *s)
	}
	sort.Slice(out, func(a, b int) bool { return fmt.Sprint(out[a].labels) < fmt.Sprint(out[b].labels) })
	return out, time.UnixMilli(latestMs), nil
}

// labelValue reads a label from one metadata entry, trying each candidate
// field in turn. The application label reports usage the API could not
// attribute (a missing field, or the API's own "Unknown" bucket) as "unknown",
// so it is queryable instead of silently losing its label.
func labelValue(md map[string]any, label, source string) string {
	val := ""
	for _, f := range packs.LabelFields(source) {
		if s, ok := md[f].(string); ok && s != "" {
			val = s
			break
		}
	}
	if label == "application" && (val == "" || strings.EqualFold(val, packs.UnknownValue)) {
		return packs.UnknownValue
	}
	return val
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func unix(t time.Time) float64 { return float64(t.UnixMilli()) / 1000 }
