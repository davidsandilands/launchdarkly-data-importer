// Command seed generates synthetic client-side traffic so a LaunchDarkly
// account has chargeback data to demo against.
//
// It needs only a client-side ID (not a secret). It never reads or writes any
// flag, project or member: it just looks like a handful of client-side apps,
// each tagged with its own application id, connecting with made-up contexts.
//
//	go run ./demo/seed -client-id <id>            # prints the plan only
//	go run ./demo/seed -client-id <id> -send      # sends the traffic
//
// Context keys are deterministic, so running it twice does not inflate the
// monthly active contexts: the same keys are counted once.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// App is one pretend client-side application.
type App struct {
	// ID is sent as the SDK application id. Empty means untagged, which the
	// usage API reports as unknown.
	ID       string
	Version  string
	Contexts int
}

// DefaultApps is the demo estate. Untagged traffic and overlapping contexts
// are deliberate: they exercise the unknown bucket and the allocation rule.
var DefaultApps = []App{
	{ID: "checkout-web", Version: "2.4.1", Contexts: 1200},
	{ID: "mobile-ios", Version: "5.8.0", Contexts: 900},
	{ID: "mobile-android", Version: "5.8.2", Contexts: 700},
	{ID: "marketing-site", Version: "1.12.0", Contexts: 300},
	{ID: "", Version: "", Contexts: 250},
}

// OverlapPercent of each app's contexts are also seen by the next app in the
// list, so applications overlap the way real users do.
const OverlapPercent = 15

// Visit is one context seen by one app.
type Visit struct {
	App Contextual
	Key string
}

// Contextual carries the app identity for a visit.
type Contextual struct{ ID, Version string }

// Plan expands apps into visits. It is pure, so it can be tested.
func Plan(apps []App, scale float64) []Visit {
	var visits []Visit
	for i, a := range apps {
		n := int(float64(a.Contexts) * scale)
		name := a.ID
		if name == "" {
			name = "untagged"
		}
		for j := 0; j < n; j++ {
			visits = append(visits, Visit{Contextual{a.ID, a.Version}, fmt.Sprintf("demo-%s-%05d", name, j)})
		}
		// Overlap: the first OverlapPercent of this app's users also use the next app.
		if i+1 < len(apps) {
			next := apps[i+1]
			for j := 0; j < n*OverlapPercent/100; j++ {
				visits = append(visits, Visit{Contextual{next.ID, next.Version}, fmt.Sprintf("demo-%s-%05d", name, j)})
			}
		}
	}
	return visits
}

// Distinct returns the number of distinct context keys in a plan.
func Distinct(vs []Visit) int {
	seen := map[string]struct{}{}
	for _, v := range vs {
		seen[v.Key] = struct{}{}
	}
	return len(seen)
}

func tags(c Contextual) string {
	if c.ID == "" {
		return ""
	}
	t := "application-id/" + c.ID
	if c.Version != "" {
		t += " application-version/" + c.Version
	}
	return t
}

func main() {
	clientID := flag.String("client-id", "", "client-side ID of the environment to seed")
	send := flag.Bool("send", false, "send the traffic; without this only the plan is printed")
	scale := flag.Float64("scale", 1, "multiply the number of contexts per app")
	workers := flag.Int("workers", 8, "concurrent requests")
	flag.Parse()
	if *clientID == "" {
		fmt.Fprintln(os.Stderr, "seed: -client-id is required")
		os.Exit(2)
	}

	visits := Plan(DefaultApps, *scale)
	perApp := map[string]int{}
	for _, v := range visits {
		k := v.App.ID
		if k == "" {
			k = "(untagged)"
		}
		perApp[k]++
	}
	names := make([]string, 0, len(perApp))
	for k := range perApp {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Printf("plan: %d visits, %d distinct contexts\n", len(visits), Distinct(visits))
	for _, k := range names {
		fmt.Printf("  %-16s %d\n", k, perApp[k])
	}
	if !*send {
		fmt.Println("dry run: pass -send to send this traffic")
		return
	}

	hc := &http.Client{Timeout: 20 * time.Second}
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		ok, fail int
		firstErr error
	)
	jobs := make(chan Visit)
	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range jobs {
				err := visit(context.Background(), hc, *clientID, v)
				mu.Lock()
				if err != nil {
					fail++
					if firstErr == nil {
						firstErr = err
					}
				} else {
					ok++
				}
				mu.Unlock()
			}
		}()
	}
	for _, v := range visits {
		jobs <- v
	}
	close(jobs)
	wg.Wait()
	fmt.Printf("sent: %d ok, %d failed\n", ok, fail)
	if firstErr != nil {
		fmt.Fprintln(os.Stderr, "first error:", firstErr)
		os.Exit(1)
	}
	fmt.Println("usage data can take a while to appear in the usage API; check again later")
}

// visit does what a client-side SDK does on start: request evaluations for the
// context, then report an identify event for it.
func visit(ctx context.Context, hc *http.Client, clientID string, v Visit) error {
	lc := map[string]any{"kind": "user", "key": v.Key, "name": "Demo " + v.Key}
	raw, _ := json.Marshal(lc)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://clientsdk.launchdarkly.com/sdk/evalx/"+clientID+"/contexts/"+base64.URLEncoding.EncodeToString(raw), nil)
	setHeaders(req, v.App)
	if err := do(hc, req); err != nil {
		return fmt.Errorf("evaluate: %w", err)
	}

	ev, _ := json.Marshal([]map[string]any{{
		"kind": "identify", "creationDate": time.Now().UnixMilli(), "context": lc,
	}})
	req, _ = http.NewRequestWithContext(ctx, http.MethodPost,
		"https://events.launchdarkly.com/events/bulk/"+clientID, bytes.NewReader(ev))
	setHeaders(req, v.App)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-LaunchDarkly-Event-Schema", "4")
	if err := do(hc, req); err != nil {
		return fmt.Errorf("events: %w", err)
	}
	return nil
}

func setHeaders(req *http.Request, c Contextual) {
	req.Header.Set("User-Agent", "ld-data-importer-demo-seeder/dev")
	if t := tags(c); t != "" {
		req.Header.Set("X-LaunchDarkly-Tags", t)
	}
}

func do(hc *http.Client, req *http.Request) error {
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: HTTP %d", req.Method, strings.SplitN(req.URL.Path, "/", 4)[1], resp.StatusCode)
	}
	return nil
}
