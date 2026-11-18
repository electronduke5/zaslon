package netwatch

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Route is the address an AI service's own server sees for us, and its
// country as that server's CDN (Cloudflare) places it.
type Route struct {
	IP      string `json:"ip"`
	Country string `json:"country"`
}

// Some VPNs route by domain: the IP services go through the tunnel while
// claude.ai or api.openai.com quietly go direct, with the real address. Asking
// the services themselves catches that. These domains sit behind Cloudflare,
// which answers /cdn-cgi/trace with "ip=" and "loc=" on the same route the
// app's own requests take.
var serviceDomains = map[string][]string{
	"claude":     {"claude.ai", "api.anthropic.com"},
	"chatgpt":    {"chatgpt.com", "api.openai.com"},
	"codex":      {"chatgpt.com", "api.openai.com"},
	"perplexity": {"www.perplexity.ai"},
}

// ServiceDomains lists the domains to check for an app preset, if any.
func ServiceDomains(appID string) []string { return serviceDomains[appID] }

// Routes asks each domain what address it sees. A domain that didn't answer is
// left out: a service being down is not a leak.
func Routes(ctx context.Context, domains []string, timeout time.Duration) map[string]Route {
	out := map[string]Route{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	c := HTTPClient(timeout)
	for _, d := range domains {
		wg.Add(1)
		go func(d string) {
			defer wg.Done()
			if r, ok := trace(ctx, c, d, timeout); ok {
				mu.Lock()
				out[d] = r
				mu.Unlock()
			}
		}(d)
	}
	wg.Wait()
	return out
}

func trace(ctx context.Context, c *http.Client, domain string, timeout time.Duration) (Route, bool) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "https://"+domain+"/cdn-cgi/trace", nil)
	if err != nil {
		return Route{}, false
	}
	resp, err := c.Do(req)
	if err != nil {
		return Route{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Route{}, false
	}
	return parseTrace(io.LimitReader(resp.Body, 4096))
}

func parseTrace(r io.Reader) (Route, bool) {
	var rt Route
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		switch k {
		case "ip":
			if net.ParseIP(v) != nil {
				rt.IP = v
			}
		case "loc":
			if len(v) == 2 && v != "XX" && v != "T1" { // XX unknown, T1 Tor
				rt.Country = strings.ToUpper(v)
			}
		}
	}
	return rt, rt.IP != ""
}
