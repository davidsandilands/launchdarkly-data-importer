// Command ld-pack-exporter serves LaunchDarkly data packs as Prometheus metrics.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"ld-data-packs/internal/exporter"
	"ld-data-packs/internal/ldapi"
	"ld-data-packs/packs"
)

var version = "dev"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("exiting", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	var (
		listen  = flag.String("listen", env("LISTEN_ADDR", ":9712"), "address to serve /metrics on")
		baseURL = flag.String("base-url", env("LD_BASE_URL", "https://app.launchdarkly.com"), "LaunchDarkly API base URL (use your federal or EU instance URL if applicable)")
		names   = flag.String("packs", env("PACKS", "usage"), "comma-separated packs to serve")
		packDir = flag.String("pack-dir", env("PACK_DIR", ""), "load packs from this directory instead of the built-in copies")
		ttl     = flag.Duration("cache-ttl", envDuration("CACHE_TTL", 10*time.Minute), "how long to reuse a successful API fetch")
	)
	flag.Parse()

	token, err := readToken()
	if err != nil {
		return err
	}
	ps, err := packs.Load(*packDir, strings.Split(*names, ","))
	if err != nil {
		return err
	}

	client := ldapi.New(*baseURL, token, "ld-pack-exporter/"+version)
	reg := prometheus.NewRegistry()
	reg.MustRegister(exporter.New(client, ps, *ttl, log))

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError)}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })

	log.Info("listening", "addr", *listen, "packs", *names, "version", version)
	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// readToken takes LD_API_TOKEN, or the contents of LD_API_TOKEN_FILE for
// mounted secrets.
func readToken() (string, error) {
	if t := os.Getenv("LD_API_TOKEN"); t != "" {
		return t, nil
	}
	if f := os.Getenv("LD_API_TOKEN_FILE"); f != "" {
		b, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	return "", errors.New("set LD_API_TOKEN or LD_API_TOKEN_FILE")
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(k)); err == nil {
		return d
	}
	return def
}
