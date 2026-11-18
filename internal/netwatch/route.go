package netwatch

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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
	return RoutesVia(ctx, SystemProxy(), domains, timeout)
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

// ClaudeCodeProxy is the proxy Claude Code is told to use in
// ~/.claude/settings.json ("env": {"HTTPS_PROXY": ...}), or nil. Claude Code
// takes that path whatever the system says, so its route is checked through it.
func ClaudeCodeProxy() *url.URL {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		return nil
	}
	var s struct {
		Env map[string]string `json:"env"`
	}
	if json.Unmarshal(b, &s) != nil {
		return nil
	}
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "HTTP_PROXY", "http_proxy"} {
		if v := strings.TrimSpace(s.Env[k]); v != "" {
			if !strings.Contains(v, "://") {
				v = "http://" + v
			}
			if u, err := url.Parse(v); err == nil && u.Host != "" {
				return u
			}
		}
	}
	return nil
}

// RoutesVia is Routes through a given proxy instead of the system's.
func RoutesVia(ctx context.Context, proxy *url.URL, domains []string, timeout time.Duration) map[string]Route {
	out := map[string]Route{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	c := client(proxy, timeout, "tcp")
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
