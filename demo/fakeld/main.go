// Command fakeld is a stand-in for the LaunchDarkly usage API that replays the
// recorded and hand-built fixtures in each pack's testdata directory. It lets
// the exporter be demoed with no account and no token.
//
//	go run ./demo/fakeld                      # listens on :9799
//	LD_BASE_URL=http://127.0.0.1:9799 LD_API_TOKEN=demo ld-pack-exporter
//
// Requests that group by sdkAppId are answered from the chargeback pack,
// everything else from the usage pack. The query window is ignored.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// fixturePath picks the fixture file for a request, or "" if there is none.
func fixturePath(packsDir, urlPath string, groupBy []string) string {
	base := path.Base(urlPath)
	for _, g := range groupBy {
		if g == "sdkAppId" {
			return filepath.Join(packsDir, "chargeback", "testdata", base+"."+strings.Join(groupBy, "-")+".json")
		}
	}
	return filepath.Join(packsDir, "usage", "testdata", base+".json")
}

func handler(packsDir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := fixturePath(packsDir, r.URL.Path, r.URL.Query()["groupBy"])
		b, err := os.ReadFile(file)
		if err != nil {
			log.Printf("404 %s?%s (no fixture %s)", r.URL.Path, r.URL.RawQuery, file)
			http.NotFound(w, r)
			return
		}
		log.Printf("200 %s?%s -> %s", r.URL.Path, r.URL.RawQuery, filepath.Base(file))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	})
}

func main() {
	listen := flag.String("listen", ":9799", "address to listen on")
	packsDir := flag.String("packs-dir", "packs", "directory holding each pack's testdata")
	flag.Parse()
	log.Printf("fakeld: replaying fixtures from %s on %s", *packsDir, *listen)
	log.Fatal(http.ListenAndServe(*listen, handler(*packsDir)))
}
