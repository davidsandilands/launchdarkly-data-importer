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

	"ld-data-packs/internal/docs"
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
	if len(os.Args) > 1 && os.Args[1] == "docs" {
		return runDocs(os.Args[2:])
	}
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
	catalog := docs.Build(ps)
	catalogJSON, err := catalog.JSON()
	if err != nil {
		return err
	}
	catalogMD := docs.Bundle(ps)
	mux.HandleFunc("/docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		fmt.Fprint(w, catalogMD)
	})
	mux.HandleFunc("/metrics.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(catalogJSON)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })

	log.Info("listening", "addr", *listen, "packs", *names, "version", version)
	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// runDocs prints the metric documentation for the selected packs. It needs no
// token and makes no network calls, so `docker run <image> docs` works anywhere.
func runDocs(args []string) error {
	fs := flag.NewFlagSet("docs", flag.ContinueOnError)
	var (
		names   = fs.String("packs", env("PACKS", "usage"), "comma-separated packs to document")
		packDir = fs.String("pack-dir", env("PACK_DIR", ""), "load packs from this directory instead of the built-in copies")
		format  = fs.String("format", "catalog", "catalog (markdown for everything served), reference (one-page metric tables), contract (one pack's CONTRACT.md) or json")
		out     = fs.String("o", "", "write to this file instead of stdout")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	ps, err := packs.Load(*packDir, strings.Split(*names, ","))
	if err != nil {
		return err
	}
	var text string
	switch *format {
	case "catalog":
		text = docs.Bundle(ps)
	case "reference":
		text = docs.Reference(ps)
	case "contract":
		if len(ps) != 1 {
			return errors.New("-format contract documents one pack; pass -packs <name>")
		}
		text = docs.Contract(ps[0])
	case "json":
		b, err := docs.Build(ps).JSON()
		if err != nil {
			return err
		}
		text = string(b) + "\n"
	default:
		return fmt.Errorf("unknown format %q", *format)
	}
	if *out != "" {
		return os.WriteFile(*out, []byte(text), 0o644)
	}
	_, err = fmt.Fprint(os.Stdout, text)
	return err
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
