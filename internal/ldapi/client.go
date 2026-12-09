// Package ldapi is a minimal read-only client for the LaunchDarkly REST API.
package ldapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// maxRateLimitWait caps how long a request will wait on a 429 before giving up.
// Scrapes have their own timeout, so long waits are pointless.
const maxRateLimitWait = 10 * time.Second

type Client struct {
	BaseURL   string
	Token     string
	UserAgent string
	HTTP      *http.Client
	sleep     func(context.Context, time.Duration) error
}

func New(baseURL, token, userAgent string) *Client {
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Token:     token,
		UserAgent: userAgent,
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		sleep:     sleepCtx,
	}
}

// Get performs a GET with the API version header pinned. On a 429 it waits
// for the advertised reset (up to maxRateLimitWait) and retries, at most twice.
func (c *Client) Get(ctx context.Context, path, apiVersion string, q url.Values) ([]byte, error) {
	u := c.BaseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", c.Token)
		req.Header.Set("LD-API-Version", apiVersion)
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json")

		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		switch {
		case resp.StatusCode == http.StatusOK:
			return body, nil
		case resp.StatusCode == http.StatusTooManyRequests && attempt < 2:
			wait := retryAfter(resp.Header, time.Now())
			if wait > maxRateLimitWait {
				return nil, fmt.Errorf("GET %s: rate limited, reset in %s", path, wait.Round(time.Second))
			}
			if err := c.sleep(ctx, wait); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("GET %s: %s: %s", path, resp.Status, truncate(body, 200))
		}
	}
}

// retryAfter reads Retry-After (seconds) or X-Ratelimit-Reset (epoch millis).
func retryAfter(h http.Header, now time.Time) time.Duration {
	if s := h.Get("Retry-After"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			return time.Duration(n) * time.Second
		}
	}
	if s := h.Get("X-Ratelimit-Reset"); s != "" {
		if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
			if d := time.UnixMilli(ms).Sub(now); d > 0 {
				return d
			}
			return 0
		}
	}
	return time.Second
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "..."
	}
	return string(b)
}
