package guard

import (
	"testing"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/procs"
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

func trustedNet(name, id string) config.TrustedNetwork {
	return config.TrustedNetwork{Name: name, ID: id}
}

// The user's setup: the VPN sends some IP services another way (here a Russian
// outbound), while claude.ai and api.anthropic.com go through the German VPN.
func splitProbe(h *harness, claudeRoutes []Route) {
	h.probeFull(ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 3, Others: []string{"80.93.1.1", "80.93.1.2"},
		Routes: map[string][]Route{"claude": claudeRoutes}})
}

func TestSplitRoutingTrustsTheServiceRoute(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	splitProbe(h, []Route{{IP: "64.137.54.87", Country: "NL"}, {IP: "64.137.54.87", Country: "NL"}})
	h.want(OK)
	if h.p.frozen[claude.PID] {
		t.Fatal("claude frozen although its own service sees the VPN")
	}
	if !h.g.Snapshot(h.now).SplitRouting {
		t.Fatal("split routing not reported")
	}
}

func TestSplitRoutingWithoutRouteInfoStaysStrict(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	splitProbe(h, nil) // services didn't answer: the IP services decide, and they disagree
	h.want(Suspect)
	if s := h.g.Snapshot(h.now); s.Reason != Unconfirmed {
		t.Fatalf("reason %v", s.Reason)
	}
}

func TestServiceRouteOverridesAllowedGeneralIP(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	// General IP is the VPN, but claude.ai is routed direct.
	h.probeFull(ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2,
		Routes: map[string][]Route{"claude": {{IP: "95.24.1.1", Country: "RU"}}}})
	h.want(Suspect)
}

func TestServiceRouteOverridesDisallowedGeneralIP(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	// Most IP services go direct (RU), claude's services through the VPN.
	h.probeFull(ProbeResult{IP: "95.24.1.1", Country: "RU", Votes: 3,
		Routes: map[string][]Route{"claude": {{IP: "64.137.54.87", Country: "NL"}}}})
	h.want(OK)
}

func TestAppWithoutRouteInfoInSameGroupStaysStrict(t *testing.T) {
	h := okHarness(t)
	// Telegram in the same group has no route answers.
	tg := procs.Proc{PID: 300, Name: "Telegram", Path: "/Applications/Telegram.app/Contents/MacOS/Telegram"}
	h.g.cfg.Apps = append(h.g.cfg.Apps, "telegram")
	h.g.setConfig(h.g.cfg)
	h.p.procs = append(h.p.procs, tg)
	h.step(0)
	h.probeFull(ProbeResult{IP: "95.24.1.1", Country: "RU", Votes: 3,
		Routes: map[string][]Route{"claude": {{IP: "64.137.54.87", Country: "NL"}}}})
	h.want(Suspect)
	if !h.p.frozen[tg.PID] {
		t.Fatal("telegram not frozen on a disallowed IP")
	}
}
