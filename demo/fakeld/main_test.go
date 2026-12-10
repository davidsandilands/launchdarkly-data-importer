package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutesByGroupBy(t *testing.T) {
	srv := httptest.NewServer(handler("../../packs"))
	defer srv.Close()

	cases := []struct {
		url      string
		wantCode int
		wantBody string
	}{
		{"/api/v2/usage/clientside-mau?groupBy=sdkAppId", 200, "checkout-web"},
		{"/api/v2/usage/clientside-mau?groupBy=projectId&groupBy=environmentId&groupBy=sdkAppId", 200, "sdkAppId"},
		{"/api/v2/usage/clientside-mau?groupBy=projectId&groupBy=environmentId", 200, "series"},
		{"/api/v2/usage/nope?groupBy=projectId", 404, ""},
	}
	for _, c := range cases {
		resp, err := http.Get(srv.URL + c.url)
		if err != nil {
			t.Fatal(err)
		}
		buf := new(strings.Builder)
		b := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(b)
			buf.Write(b[:n])
			if err != nil {
				break
			}
		}
		resp.Body.Close()
		if resp.StatusCode != c.wantCode || !strings.Contains(buf.String(), c.wantBody) {
			t.Errorf("%s: got %d, want %d containing %q", c.url, resp.StatusCode, c.wantCode, c.wantBody)
		}
	}
}
