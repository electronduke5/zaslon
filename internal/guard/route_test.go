package guard

import (
	"testing"

	"github.com/ef1m03/kordon/internal/config"
)

func routeProbe(h *harness, routes map[string][]Route) {
	h.probeFull(ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, Routes: routes})
}

func TestRouteLeakFreezesTheApp(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	// The IP services see the VPN, but claude.ai sees the home address.
	routeProbe(h, map[string][]Route{"claude": {{IP: "64.137.54.87", Country: "NL"}, {IP: "95.24.1.1", Country: "RU"}}})
	h.want(Suspect)
	if s := h.g.Snapshot(h.now); s.Reason != RouteLeak || len(s.RouteLeaks["Claude"]) != 1 {
		t.Fatalf("snapshot %+v", s)
	}
	if !h.p.frozen[claude.PID] {
		t.Fatal("claude not frozen on a route leak")
	}
	h.step(0)
	routeProbe(h, map[string][]Route{"claude": {{IP: "64.137.54.87", Country: "NL"}}})
	h.want(OK)
}

func TestRouteNotCheckedIsNotALeak(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	routeProbe(h, nil) // services didn't answer
	h.want(OK)
}

func TestRouteCheckOff(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.RouteCheck = false
	h.step(0)
	routeProbe(h, map[string][]Route{"claude": {{IP: "95.24.1.1", Country: "RU"}}})
	h.want(OK)
}

func TestRouteLeakIgnoredOnTrustedNetwork(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.TrustedNetworks = append(h.g.cfg.TrustedNetworks, trustedNet("office", "aa:bb"))
	h.step(0)
	h.probeFull(ProbeResult{IP: "95.24.1.1", Country: "RU", Votes: 2, NetID: "aa:bb",
		Routes: map[string][]Route{"claude": {{IP: "95.24.1.1", Country: "RU"}}}})
	h.want(OK)
}

func trustedNet(name, id string) config.TrustedNetwork { return config.TrustedNetwork{Name: name, ID: id} }
