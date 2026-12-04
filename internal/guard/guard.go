// Package guard is Zaslon's core: it decides when the protected apps may run.
//
//	Starting ──first check──▶ OK ◀───────── allowed IP ──────────┐
//	                           │                                 │
//	         network changed / IP not allowed / offline          │
//	                           ▼                                 │
//	                        Suspect (apps frozen) ── grace ──▶ Blocked (apps closed)
//
// Suspect freezes the apps instead of killing them: if the right IP comes back
// within the grace period they continue as if nothing happened.
//
// Apps with their own rules (app_rules) form separate groups, each with its own
// state: Claude can be frozen while Cursor, allowed in more countries, runs on.
//
// Guard does no I/O of its own beyond Deps and is driven by Step and HandleProbe,
// so tests can run it on a fake clock.
package guard

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/procs"
	"github.com/electronduke5/zaslon/internal/tz"
)

type Status int

const (
	Starting Status = iota // the first IP check hasn't finished
	OK                     // apps may run
	Suspect                // apps frozen, waiting for an allowed IP
	Blocked                // apps closed until an allowed IP is back
)

// worse orders statuses for the overall state shown in the menu.
func worse(a, b Status) bool {
	rank := map[Status]int{OK: 0, Starting: 1, Suspect: 2, Blocked: 3}
	return rank[a] > rank[b]
}

type Reason int

const (
	NoReason     Reason = iota
	NetChanged          // routine re-check after a network change
	IPNotAllowed        // the public IPv4 is not on the allow-list
	Offline             // no internet
	IPv6Leak            // IPv4 is fine, but there is a public IPv6 that isn't allowed
	Unconfirmed         // services disagree about the IP, or too few answered
	DNSLeak             // DNS lookups go out somewhere else than the VPN (dns_check: block)
	Sleeping            // the computer slept: wait for a check made after the wake
	RouteLeak           // the app's own service sees an address that isn't allowed
)

// Route is what an AI service's server sees: address and country, and the
// path the check took ("" the system's, else e.g. "Claude Code proxy").
type Route struct{ IP, Country, Via string }

// Quiet: a routine hold that isn't worth a notification.
func (r Reason) Quiet() bool { return r == NetChanged || r == Sleeping }

// maxStaleDrops: stale answers dropped in a row before one is taken anyway.
const maxStaleDrops = 3

// lostWake: asleep for this long by the monotonic clock means the wake event was lost.
const lostWake = 15 * time.Second

// sleepGap: a step this late (wall clock) means the computer was asleep, even
// if the OS didn't tell us.
const sleepGap = 30 * time.Second

const (
	// FastCheck is the re-check interval while something is wrong.
	FastCheck = 2 * time.Second
	// OfflineRetry: how soon a failed check is repeated before saying "offline".
	OfflineRetry = 2 * time.Second
	// probeStuck guards against a check that never reports back.
	probeStuck = 30 * time.Second
	historyLen = 50
)

// Forever pauses until Zaslon restarts.
const Forever = time.Duration(1<<63 - 1)

type ProbeResult struct {
	IP, Country     string
	Votes           int      // how many IP services agreed on IP
	Others          []string // other addresses some services reported
	IP6, Country6   string   // public IPv6, empty if there is none
	DNS, DNSCountry string   // public address of the DNS resolver in use
	NetID           string   // identifies the local network (the router's MAC)
	// Routes: per app preset id, what its services' servers see. Missing means
	// not checked or no answer, which is not a leak.
	Routes map[string][]Route
	// Started is when the check began; answers that began before the last
	// network change or wake are stale. Zero: unknown (tests).
	Started time.Time
	// TimeZone is the system time zone at the time of the check.
	TimeZone string
	Err      error
}

type Deps struct {
	Fingerprint func() string
	// StartProbe begins an IP check in the background; its result must come back through HandleProbe.
	StartProbe func(c *config.Config)
	Procs      procs.Controller
	SaveConfig func(*config.Config) error
	Self       int
	// OnNetChange runs (in the background) when the local network changes.
	OnNetChange func()
}

// group is a set of apps sharing one allow-list, with its own state.
type group struct {
	key        string // "" for the shared rules, else the app_rules key
	tgts       []procs.Target
	status     Status
	reason     Reason
	since      time.Time
	frozen     map[int]procs.Proc
	closing    map[int]time.Time
	running    []procs.Proc
	notifiedKO bool // "can't start" already said during this block
}

func newGroup(key string, st Status) *group {
	return &group{key: key, status: st, frozen: map[int]procs.Proc{}, closing: map[int]time.Time{}}
}

func (gr *group) names() []string {
	var n []string
	for _, t := range gr.tgts {
		n = append(n, t.Name)
	}
	return n
}

type Guard struct {
	mu     sync.Mutex
	d      Deps
	cfg    *config.Config
	groups []*group

	ip, country  string
	ip6, cc6     string
	votes        int
	others       []string
	dns, dnsCC   string
	netID        string
	offline      bool
	known        bool // at least one check finished
	lastFP       string
	nextCheck    time.Time
	probing      bool
	probeStarted time.Time
	pausedUntil  time.Time
	recovered    bool
	lastStep     time.Time
	dnsWarned    string
	tz           string
	tzWarned     string
	asleep       bool // between WillSleep and the wake
	sleepAt      time.Time
	staleBefore  time.Time // answers to checks started before this (a network change, a wake) are ignored
	staleDrops   int       // stale answers dropped in a row
	failedOnce   bool      // the last check failed while we were online: one more try before "offline"
	routes       map[string][]Route

	counters Counters
	history  []Event
	listener func(Snapshot, []Event)
	pending  []Event
	lastKey  string
}

// Counters are totals since Zaslon started, for the statistics.
type Counters struct {
	Freezes, Saves, Blocks, Killed int
	FrozenSeconds                  float64
}

func New(cfg *config.Config, d Deps) *Guard {
	g := &Guard{d: d}
	g.setConfig(cfg)
	return g
}

// OnChange is called after every change with the new state and the events since the last call.
func (g *Guard) OnChange(f func(Snapshot, []Event)) {
	g.mu.Lock()
	g.listener = f
	g.mu.Unlock()
}

// setConfig applies a config and regroups the apps, keeping each group's state.
// It returns apps it un-froze because their rule went away and their new group is fine.
func (g *Guard) setConfig(c *config.Config) []procs.Proc {
	g.cfg = c.Clone()
	all := procs.Targets(g.cfg)
	byKey := map[string][]procs.Target{}
	order := []string{""}
	for _, t := range all {
		key := ""
		if _, ok := g.cfg.AppRules[t.ID]; ok {
			key = t.ID
		}
		if _, seen := byKey[key]; !seen && key != "" {
			order = append(order, key)
		}
		byKey[key] = append(byKey[key], t)
	}
	old := map[string]*group{}
	for _, gr := range g.groups {
		old[gr.key] = gr
	}
	// A new group starts where the shared group is: reevaluateAll fixes it right
	// after, except while offline, and then the shared group's state is the right one.
	base := old[""]
	var groups []*group
	for _, key := range order {
		gr, ok := old[key]
		if !ok {
			gr = newGroup(key, Starting)
			if base != nil {
				gr.status, gr.reason, gr.since = base.status, base.reason, base.since
			}
		}
		delete(old, key)
		gr.tgts = byKey[key]
		groups = append(groups, gr)
	}
	g.groups = groups
	// Apps of a group that's gone move to the group that owns them now, so the
	// next evaluation resumes them with the usual notice; anything left is resumed.
	var resumed, release []procs.Proc
	for _, gone := range old {
		for pid, p := range gone.frozen {
			if to := g.ownerOf(p); to != nil && to.status != OK {
				to.frozen[pid] = p
			} else {
				release = append(release, p)
				if !gone.reason.Quiet() {
					resumed = append(resumed, p)
				}
			}
		}
	}
	for _, p := range procs.ChildrenFirst(release) {
		_ = g.d.Procs.Resume(p)
	}
	return resumed
}

func (g *Guard) paused(now time.Time) bool { return now.Before(g.pausedUntil) }

func (g *Guard) allowFor(gr *group) config.Allow {
	if gr.key == "" {
		return g.cfg.Allow
	}
	return g.cfg.AppRules[gr.key]
}

func (g *Guard) trusted() bool {
	_, ok := g.cfg.Trusted(g.netID)
	return ok
}

// dnsLeak: the resolver is in another country than the VPN exit, and that country isn't allowed either.
func (g *Guard) dnsLeak(a config.Allow) bool {
	return g.dnsCC != "" && g.country != "" && g.dnsCC != g.country && !slices.Contains(a.Countries, g.dnsCC)
}

func (g *Guard) emit(now time.Time, e Event) {
	e.At = now
	switch e.Kind {
	case EvFrozen:
		g.counters.Freezes++
	case EvResumed:
		g.counters.Saves++
	case EvBlocked:
		g.counters.Blocks++
	case EvKilledNew:
		g.counters.Killed++
	}
	g.history = append(g.history, e)
	if len(g.history) > historyLen {
		g.history = g.history[len(g.history)-historyLen:]
	}
	g.pending = append(g.pending, e)
}

// publish must be called with g.mu held; it runs the listener without the lock.
func (g *Guard) publish(now time.Time) {
	s := g.snapshot(now)
	key := s.key()
	if key == g.lastKey && len(g.pending) == 0 {
		return
	}
	g.lastKey = key
	evs := g.pending
	g.pending = nil
	if f := g.listener; f != nil {
		g.mu.Unlock()
		f(s, evs)
		g.mu.Lock()
	}
}

// Step runs every ~500 ms and on OS network events: notices network changes,
// schedules checks, enforces the state.
func (g *Guard) Step(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.lastStep.IsZero() {
		if dt := now.Sub(g.lastStep).Seconds(); dt > 0 && dt < 5 && g.anyAlarm() {
			g.counters.FrozenSeconds += dt
		}
		// Round(0) drops the monotonic reading: on macOS it stops while asleep.
		if !g.asleep && now.Round(0).Sub(g.lastStep.Round(0)) > sleepGap {
			g.wake(now, true)
		}
		// "Will sleep" without a wake (a lost event, a cancelled sleep): steps
		// keep coming, so the computer is awake. The monotonic clock doesn't run
		// while asleep, so this counts awake time only.
		if g.asleep && now.Sub(g.sleepAt) > lostWake {
			g.wake(now, false)
		}
	}
	g.lastStep = now

	if fp := g.d.Fingerprint(); fp != g.lastFP {
		if g.lastFP != "" {
			g.emit(now, Event{Kind: EvNetChanged})
			if f := g.d.OnNetChange; f != nil {
				go f()
			}
			if g.cfg.FreezeOnNetworkChange && !g.paused(now) {
				for _, gr := range g.groups {
					if gr.status == OK {
						g.toSuspect(now, gr, NetChanged)
					}
				}
			}
		}
		g.lastFP = fp
		g.nextCheck = now // check the IP right away
		g.staleBefore = now
		g.probing = false // don't wait for the check made on the old network
	}

	if !g.pausedUntil.IsZero() && !g.paused(now) {
		g.pausedUntil = time.Time{}
		g.emit(now, Event{Kind: EvUnpaused})
		g.nextCheck = now
	}

	if g.probing && now.Sub(g.probeStarted) > probeStuck {
		g.probing = false
	}
	if !g.probing && !now.Before(g.nextCheck) {
		g.probing = true
		g.probeStarted = now
		g.d.StartProbe(g.cfg.Clone())
	}

	for _, gr := range g.groups {
		if gr.status == Suspect && !g.asleep && !g.cfg.KeepFrozen && now.Sub(gr.since) >= g.cfg.Grace.D() {
			g.toBlocked(now, gr)
		}
	}
	g.enforce(now)
	g.publish(now)
}

// CloseNow closes the frozen apps at once instead of waiting out the grace period.
func (g *Guard) CloseNow(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	for _, gr := range g.groups {
		if gr.status == Suspect && len(gr.frozen) > 0 {
			g.toBlocked(now, gr)
		}
	}
}

// WillSleep freezes the protected apps before the computer sleeps. On wake the
// Wi-Fi often connects before the VPN, and the apps would get their first
// requests out with the real address. They stay frozen until a check made after
// the wake says the network is fine.
func (g *Guard) WillSleep(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	g.asleep = true
	g.sleepAt = now
	g.probing = false // a check in flight was made before the sleep
	if g.paused(now) {
		return
	}
	for _, gr := range g.groups {
		if gr.status == OK || gr.status == Starting {
			g.toSuspect(now, gr, Sleeping)
		}
	}
}

// Woke is called when the OS reports the wake.
func (g *Guard) Woke(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	g.wake(now, false)
}

// wake restarts the grace period (the sleep doesn't count) and asks for a fresh
// check; results of checks started before now are ignored. missed: the OS told
// us nothing, the apps already ran a moment, hold them now.
func (g *Guard) wake(now time.Time, missed bool) {
	g.asleep = false
	g.staleBefore = now
	g.probing = false
	g.nextCheck = now
	g.lastFP = g.d.Fingerprint() // the new network is the reason for this check already
	if g.paused(now) {
		return
	}
	for _, gr := range g.groups {
		switch {
		case gr.status == Suspect:
			gr.since = now
		case missed && (gr.status == OK || gr.status == Starting):
			g.toSuspect(now, gr, Sleeping)
		}
	}
}

// HandleProbe takes the result of an IP check started by StartProbe.
func (g *Guard) HandleProbe(now time.Time, r ProbeResult) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	started := r.Started
	if started.IsZero() {
		started = g.probeStarted
	}
	if g.asleep {
		return
	}
	if started.Before(g.staleBefore) && g.staleDrops < maxStaleDrops {
		// Made on the previous network or before the sleep: it says nothing
		// about now. If no newer check is running, Step starts one. A network
		// that keeps changing would starve every check, so after a few drops in
		// a row the answer is taken anyway: deciding beats hanging.
		g.staleDrops++
		if g.probeStarted.Before(g.staleBefore) {
			g.probing = false
			g.nextCheck = now
		}
		return
	}
	g.staleDrops = 0
	g.probing = false
	g.known = true

	if r.NetID != g.netID {
		g.netID = r.NetID
		if n, ok := g.cfg.Trusted(r.NetID); ok {
			g.emit(now, Event{Kind: EvTrusted, Network: n.Name})
		}
	}

	if r.Err != nil {
		// One failed check while online is often a slow DNS resolver, not a
		// lost connection: ask again shortly before freezing anything. While
		// the services don't answer, the apps' traffic isn't going out either,
		// and a network change is still caught at once by the fingerprint.
		if g.known && !g.offline && g.ip != "" && !g.failedOnce {
			g.failedOnce = true
			g.nextCheck = now.Add(OfflineRetry)
			return
		}
		g.failedOnce = false
		if !g.offline {
			g.emit(now, Event{Kind: EvOffline})
		}
		g.offline, g.ip, g.country, g.ip6, g.cc6, g.votes, g.others = true, "", "", "", "", 0, nil
		g.dns, g.dnsCC = "", ""
		g.nextCheck = now.Add(FastCheck)
		if g.paused(now) {
			return
		}
		for _, gr := range g.groups {
			switch {
			case g.cfg.BlockWhenOffline && (gr.status == OK || gr.status == Starting):
				g.toSuspect(now, gr, Offline)
			case gr.status == Suspect:
				gr.reason = Offline
			case !g.cfg.BlockWhenOffline && gr.status == Starting:
				gr.status = OK
			}
		}
		return
	}

	g.failedOnce = false
	if g.offline {
		g.emit(now, Event{Kind: EvOnline, IP: r.IP, Country: r.Country})
	} else if g.ip != "" && r.IP != g.ip {
		g.emit(now, Event{Kind: EvIPChanged, IP: r.IP, Country: r.Country})
	}
	g.offline, g.ip, g.country = false, r.IP, r.Country
	g.ip6, g.cc6, g.votes, g.others = r.IP6, r.Country6, r.Votes, r.Others
	g.dns, g.dnsCC = r.DNS, r.DNSCountry
	g.routes = r.Routes
	g.tz = r.TimeZone
	if g.tzMismatch() {
		if k := g.tz + "|" + g.siteCountry(); k != g.tzWarned {
			g.tzWarned = k
			g.emit(now, Event{Kind: EvTimeZone, Network: g.tz, Country: g.siteCountry(), Notify: true})
		}
	}

	if g.cfg.Allow.IsEmpty() {
		// First run: whatever network the user installed Zaslon on is the right one.
		g.cfg.Allow.AddIP(r.IP)
		if r.IP6 != "" {
			g.cfg.Allow.AddIP(r.IP6)
		}
		g.save()
		g.emit(now, Event{Kind: EvAutoAllowed, IP: r.IP, Country: r.Country, Notify: true})
	}

	if g.cfg.DNSCheck == "warn" && !g.trusted() && g.dnsLeak(g.cfg.Allow) {
		if k := g.netID + "|" + g.dnsCC; k != g.dnsWarned {
			g.dnsWarned = k
			g.emit(now, Event{Kind: EvDNSLeak, IP: g.dns, Country: g.dnsCC, Notify: true})
		}
	}
	g.reevaluateAll(now)
}

// verdict says why the network is not trusted for a group, or NoReason if it is.
func (g *Guard) verdict(gr *group) Reason {
	if g.trusted() {
		return NoReason
	}
	a := g.allowFor(gr)
	if g.cfg.RouteCheck {
		switch g.routeVerdict(gr, a) {
		case routeBad:
			return RouteLeak
		case routeGood:
			// Split routing: the IP services may go another way (direct, or
			// another outbound) than the apps' own services. What those
			// servers see is what matters for these apps.
			if g.cfg.DNSCheck == "block" && g.dnsLeak(a) {
				return DNSLeak
			}
			return NoReason
		}
	}
	if !a.Matches(g.ip, g.country) {
		return IPNotAllowed
	}
	if g.votes < g.cfg.Need() || len(g.others) > 0 {
		return Unconfirmed
	}
	if g.cfg.CheckIPv6 && g.ip6 != "" && !a.Matches(g.ip6, g.cc6) {
		return IPv6Leak
	}
	if g.cfg.DNSCheck == "block" && g.dnsLeak(a) {
		return DNSLeak
	}
	return NoReason
}

type routeResult int

const (
	routeUnknown routeResult = iota // some running app has no route answers: the IP services decide
	routeGood                       // every running app's services see an allowed address
	routeBad                        // some running app's service sees an address that isn't allowed
)

// routeVerdict looks only at apps that are running: they are what gets frozen.
func (g *Guard) routeVerdict(gr *group, a config.Allow) routeResult {
	seen := map[string]bool{}
	known := true
	any := false
	for _, p := range gr.running {
		if seen[p.AppID] {
			continue
		}
		seen[p.AppID] = true
		rs := g.routes[p.AppID]
		if len(rs) == 0 {
			known = false
			continue
		}
		any = true
		for _, rt := range rs {
			if !a.Matches(rt.IP, rt.Country) {
				return routeBad
			}
		}
	}
	if any && known {
		return routeGood
	}
	return routeUnknown
}

// siteCountry is the country sites see: the AI services' view under split
// routing (they and the browser go the VPN's way), else the public IP's.
func (g *Guard) siteCountry() string {
	if g.splitRouting() {
		for _, rs := range g.routes {
			for _, rt := range rs {
				if rt.Country != "" && g.cfg.Allow.Matches(rt.IP, rt.Country) {
					return rt.Country
				}
			}
		}
	}
	return g.country
}

// tzMismatch: the system time zone isn't used in the country sites see. Only
// when the network is otherwise fine: with a home IP the clock is not the issue.
func (g *Guard) tzMismatch() bool {
	if g.cfg.TimezoneCheck == "off" || g.trusted() || g.offline {
		return false
	}
	if !g.splitRouting() && !g.cfg.Allow.Matches(g.ip, g.country) {
		return false // the IP itself is the problem; the clock can wait
	}
	cc := g.siteCountry()
	return tz.Mismatch(g.tz, cc)
}

// SplitRouting: the IP services disagree, but the apps' own services agree on
// an allowed address. The VPN sends some sites another way; not a leak.
func (g *Guard) splitRouting() bool {
	if len(g.others) == 0 && g.cfg.Allow.Matches(g.ip, g.country) {
		return false
	}
	for _, rs := range g.routes {
		for _, rt := range rs {
			if g.cfg.Allow.Matches(rt.IP, rt.Country) {
				return true
			}
		}
	}
	return false
}

// routeLeaks lists, per app name, the service addresses that aren't allowed for its group.
func (g *Guard) routeLeaks() map[string][]Route {
	out := map[string][]Route{}
	for _, gr := range g.groups {
		a := g.allowFor(gr)
		for _, t := range gr.tgts {
			for _, rt := range g.routes[t.ID] {
				if !a.Matches(rt.IP, rt.Country) {
					out[t.Name] = append(out[t.Name], rt)
				}
			}
		}
	}
	return out
}

func (g *Guard) reevaluateAll(now time.Time) {
	if g.offline || g.ip == "" {
		return
	}
	allOK := true
	for _, gr := range g.groups {
		g.reevaluate(now, gr)
		if gr.status != OK {
			allOK = false
		}
	}
	if allOK {
		g.nextCheck = now.Add(g.cfg.CheckInterval.D())
	} else {
		g.nextCheck = now.Add(FastCheck)
	}
}

func (g *Guard) reevaluate(now time.Time, gr *group) {
	if g.paused(now) {
		gr.status, gr.reason = OK, NoReason
		return
	}
	why := g.verdict(gr)
	if why == NoReason {
		g.toOK(now, gr)
		return
	}
	switch gr.status {
	case OK, Starting:
		g.toSuspect(now, gr, why)
	case Suspect:
		if gr.reason != why {
			gr.reason = why
			g.announceFrozen(now, gr)
		}
	case Blocked:
		gr.reason = why
	}
}

func (g *Guard) event(gr *group, kind EventKind, apps []string, notify bool) Event {
	return Event{Kind: kind, Reason: gr.reason, IP: g.ip, Country: g.country, IP6: g.ip6, Country6: g.cc6,
		Others: g.others, DNS: g.dns, DNSCountry: g.dnsCC, Apps: apps, Dur: g.cfg.Grace.D(), Notify: notify}
}

func (g *Guard) toOK(now time.Time, gr *group) {
	switch gr.status {
	case Suspect:
		if len(gr.frozen) > 0 && !gr.reason.Quiet() {
			g.emit(now, g.event(gr, EvResumed, procs.AppNames(mapValues(gr.frozen)), true))
		}
	case Blocked:
		g.emit(now, g.event(gr, EvUnblocked, gr.names(), true))
	}
	gr.status, gr.reason = OK, NoReason
	g.resume(gr)
	gr.closing = map[int]time.Time{}
}

func (g *Guard) toSuspect(now time.Time, gr *group, r Reason) {
	gr.status, gr.reason, gr.since = Suspect, r, now
	g.nextCheck = now
	g.enforce(now) // freeze right now, not on the next tick
	g.announceFrozen(now, gr)
}

// announceFrozen tells about the freeze unless it's a routine network-change check.
func (g *Guard) announceFrozen(now time.Time, gr *group) {
	if gr.reason.Quiet() {
		return
	}
	g.emit(now, g.event(gr, EvFrozen, procs.AppNames(mapValues(gr.frozen)), len(gr.frozen) > 0))
}

func (g *Guard) toBlocked(now time.Time, gr *group) {
	gr.status, gr.since, gr.notifiedKO = Blocked, now, false
	apps := procs.AppNames(mapValues(gr.frozen))
	for pid, p := range gr.frozen {
		if g.cfg.ClosePolitely {
			_ = g.d.Procs.Close(p) // SIGTERM, then it runs again to handle it
		} else {
			_ = g.d.Procs.Kill(p) // still frozen: it never gets the network back
		}
		gr.closing[pid] = now
	}
	gr.frozen = map[int]procs.Proc{}
	g.emit(now, g.event(gr, EvBlocked, apps, len(apps) > 0))
}

func (g *Guard) resume(gr *group) {
	for _, p := range procs.ChildrenFirst(mapValues(gr.frozen)) {
		_ = g.d.Procs.Resume(p)
	}
	gr.frozen = map[int]procs.Proc{}
}

func (g *Guard) resumeAll() {
	for _, gr := range g.groups {
		g.resume(gr)
	}
}

// anyAlarm: apps are frozen because something is wrong (not the short freeze at start).
func (g *Guard) anyAlarm() bool {
	for _, gr := range g.groups {
		if gr.status == Suspect && !gr.reason.Quiet() && len(gr.frozen) > 0 {
			return true
		}
	}
	return false
}

func (g *Guard) ownerOf(p procs.Proc) *group {
	for _, gr := range g.groups {
		if len(procs.Filter([]procs.Proc{p}, gr.tgts, g.d.Self)) > 0 {
			return gr
		}
	}
	return nil
}

// releaseUntargeted resumes frozen processes that no group claims any more.
func (g *Guard) releaseUntargeted() {
	var release []procs.Proc
	for _, gr := range g.groups {
		for pid, p := range gr.frozen {
			if len(procs.Filter([]procs.Proc{p}, gr.tgts, g.d.Self)) == 0 {
				release = append(release, p)
				delete(gr.frozen, pid)
			}
		}
	}
	for _, p := range procs.ChildrenFirst(release) {
		_ = g.d.Procs.Resume(p)
	}
}

func (g *Guard) enforce(now time.Time) {
	all, err := g.d.Procs.List()
	if err != nil {
		return
	}
	var tgts []procs.Target
	groupOf := map[string]*group{}
	for _, gr := range g.groups {
		tgts = append(tgts, gr.tgts...)
		for _, t := range gr.tgts {
			groupOf[t.ID] = gr
		}
	}
	// One pass over all targets, so a process (or a child) belongs to exactly one group.
	list := procs.Filter(all, tgts, g.d.Self)
	for _, gr := range g.groups {
		gr.running = nil
	}
	for _, p := range list {
		if gr := groupOf[p.AppID]; gr != nil {
			gr.running = append(gr.running, p)
		}
	}

	if !g.recovered {
		// If Zaslon crashed while apps were frozen, they would stay frozen forever.
		// Only apps that may run now are resumed: the others (all of them right
		// after start, while the first check runs) are frozen and owned by their
		// group below, so they are released by the normal path, never early.
		g.recovered = true
		for _, p := range procs.ChildrenFirst(list) {
			if gr := groupOf[p.AppID]; gr != nil && (g.paused(now) || gr.status == OK) {
				_ = g.d.Procs.Resume(p)
			}
		}
	}

	for _, gr := range g.groups {
		g.enforceGroup(now, gr)
	}
}

func (g *Guard) enforceGroup(now time.Time, gr *group) {
	if g.paused(now) || gr.status == OK {
		g.resume(gr)
		return
	}
	alive := map[int]bool{}
	var started []procs.Proc
	for _, p := range gr.running {
		alive[p.PID] = true
		switch gr.status {
		case Starting, Suspect:
			// A different start time means the PID went to a new process: freeze that one too.
			if f, ok := gr.frozen[p.PID]; !ok || f.Start != p.Start {
				if g.d.Procs.Freeze(p) == nil {
					gr.frozen[p.PID] = p
				}
			}
		case Blocked:
			if t, ok := gr.closing[p.PID]; ok {
				if now.Sub(t) >= g.cfg.CloseTimeout.D() {
					_ = g.d.Procs.Kill(p)
				}
				continue
			}
			// Started while blocked: nothing to save yet, so no polite close.
			_ = g.d.Procs.Kill(p)
			gr.closing[p.PID] = now
			started = append(started, p)
		}
	}
	for pid := range gr.frozen {
		if !alive[pid] {
			delete(gr.frozen, pid)
		}
	}
	for pid := range gr.closing {
		if !alive[pid] {
			delete(gr.closing, pid)
		}
	}
	if len(started) > 0 {
		g.emit(now, g.event(gr, EvKilledNew, procs.AppNames(started), !gr.notifiedKO))
		gr.notifiedKO = true
	}
}

func (g *Guard) save() {
	if g.d.SaveConfig != nil {
		_ = g.d.SaveConfig(g.cfg.Clone())
	}
}

// ---- actions from the menu, the panel and the CLI ----

// apply swaps in an edited config and re-checks everything against it.
func (g *Guard) apply(now time.Time, c *config.Config, save bool) {
	if resumed := g.setConfig(c); len(resumed) > 0 {
		g.emit(now, Event{Kind: EvResumed, IP: g.ip, Country: g.country, Apps: procs.AppNames(resumed), Notify: true})
	}
	g.releaseUntargeted()
	if save {
		g.save()
	}
	g.reevaluateAll(now)
	g.enforce(now)
}

// SetConfig applies an edited config.yaml.
func (g *Guard) SetConfig(now time.Time, c *config.Config) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	g.apply(now, c, false)
}

// Update changes the config from the menu or the panel and saves it.
func (g *Guard) Update(now time.Time, fn func(*config.Config)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	c := g.cfg.Clone()
	fn(c)
	g.apply(now, c, true)
}

func (g *Guard) AllowCurrentIP(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.ip == "" {
		return false
	}
	c := g.cfg.Clone()
	added := c.Allow.AddIP(g.ip)
	if g.ip6 != "" && c.Allow.AddIP(g.ip6) {
		added = true
	}
	if !added {
		return false
	}
	g.emit(now, Event{Kind: EvAllowedIP, IP: g.ip, Country: g.country})
	g.apply(now, c, true)
	return true
}

func (g *Guard) AllowCurrentCountry(now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.country == "" {
		return false
	}
	c := g.cfg.Clone()
	added := c.Allow.AddCountry(g.country)
	if g.ip6 != "" && c.Allow.AddCountry(g.cc6) {
		added = true
	}
	if !added {
		return false
	}
	g.emit(now, Event{Kind: EvAllowedCountry, IP: g.ip, Country: g.country})
	g.apply(now, c, true)
	return true
}

// TrustCurrentNetwork marks the local network Zaslon is on as trusted.
func (g *Guard) TrustCurrentNetwork(now time.Time, name string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.netID == "" || g.trusted() {
		return false
	}
	if name = strings.TrimSpace(name); name == "" {
		name = g.netID
	}
	c := g.cfg.Clone()
	c.TrustedNetworks = append(c.TrustedNetworks, config.TrustedNetwork{Name: name, ID: g.netID})
	g.emit(now, Event{Kind: EvTrusted, Network: name})
	g.apply(now, c, true)
	return true
}

// ToggleApp turns a built-in preset on or off.
func (g *Guard) ToggleApp(now time.Time, id string) {
	g.Update(now, func(c *config.Config) {
		if i := slices.Index(c.Apps, id); i >= 0 {
			c.Apps = slices.Delete(c.Apps, i, i+1)
		} else {
			c.Apps = append(c.Apps, id)
		}
	})
}

// Pause stops protecting for d (Forever = until restart).
func (g *Guard) Pause(now time.Time, d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if d == Forever {
		g.pausedUntil = now.AddDate(100, 0, 0)
	} else {
		g.pausedUntil = now.Add(d)
	}
	for _, gr := range g.groups {
		gr.status, gr.reason = OK, NoReason
		g.resume(gr)
		gr.closing = map[int]time.Time{}
	}
	g.emit(now, Event{Kind: EvPaused, Dur: d})
}

func (g *Guard) Unpause(now time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	defer g.publish(now)
	if g.pausedUntil.IsZero() {
		return
	}
	g.pausedUntil = time.Time{}
	g.emit(now, Event{Kind: EvUnpaused})
	g.nextCheck = now
	g.reevaluateAll(now)
}

// CheckNow re-checks the IP on the next step.
func (g *Guard) CheckNow(now time.Time) {
	g.mu.Lock()
	g.nextCheck = now
	g.mu.Unlock()
}

// Shutdown un-freezes everything; called on exit.
func (g *Guard) Shutdown() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.resumeAll()
}

func (g *Guard) Snapshot(now time.Time) Snapshot {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.snapshot(now)
}

func mapValues(m map[int]procs.Proc) []procs.Proc {
	out := make([]procs.Proc, 0, len(m))
	for _, p := range m {
		out = append(out, p)
	}
	return out
}
