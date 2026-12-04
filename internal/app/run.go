package app

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/guard"
	"github.com/electronduke5/zaslon/internal/netwatch"
	"github.com/electronduke5/zaslon/internal/power"
	"github.com/electronduke5/zaslon/internal/procs"
	"github.com/electronduke5/zaslon/internal/tz"
)

const (
	tick        = 500 * time.Millisecond
	cfgPoll     = 2 * time.Second
	httpTimeout = 4 * time.Second
)

// Runner owns the guard and feeds it time, IP checks and config edits.
type Runner struct {
	G             *guard.Guard
	results       chan guard.ProbeResult
	geo           *netwatch.Geo
	ctx           context.Context
	modMu         sync.Mutex // save runs on the menu's goroutine too
	cfgMod        time.Time
	OnConfigError func(error)
	hold          *crashHold // apps the supervisor froze after a crash, until the IP is checked
	readOnly      bool       // zaslon run: never writes or re-reads config.yaml, touches nothing system-wide

	routeMu sync.Mutex
	routes  map[string][]guard.Route
	routeAt time.Time
	routeFP string
}

// routeEvery: asking the services is heavier than an IP check, so it runs less
// often, and right away after a network change.
const routeEvery = 15 * time.Second

// checkRoutes asks the services of the protected apps which address they see,
// reusing the last answers between rounds.
func (r *Runner) checkRoutes(c *config.Config) map[string][]guard.Route {
	if !c.RouteCheck {
		return nil
	}
	var apps []string
	seen := map[string]bool{}
	var domains []string
	ids := append([]string(nil), c.Apps...)
	for _, a := range c.CustomApps { // zaslon run claude: its target is called "claude"
		ids = append(ids, strings.ToLower(a.Name))
	}
	for _, id := range ids {
		if ds := netwatch.ServiceDomains(id); len(ds) > 0 {
			apps = append(apps, id)
			for _, d := range ds {
				if !seen[d] {
					seen[d] = true
					domains = append(domains, d)
				}
			}
		}
	}
	if len(domains) == 0 {
		return nil
	}
	fp := netwatch.Fingerprint()
	r.routeMu.Lock()
	fresh := fp == r.routeFP && time.Since(r.routeAt) < routeEvery
	cached := r.routes
	r.routeMu.Unlock()
	if fresh {
		return cached
	}
	seenBy := netwatch.Routes(r.ctx, domains, httpTimeout)
	out := map[string][]guard.Route{}
	for _, id := range apps {
		for _, d := range netwatch.ServiceDomains(id) {
			if rt, ok := seenBy[d]; ok {
				out[id] = append(out[id], guard.Route{IP: rt.IP, Country: rt.Country})
			}
		}
	}
	// Claude Code may have its own proxy: check that path too. Both must be
	// fine, since the Claude app takes the system's way and Claude Code its own.
	if proxy := netwatch.ClaudeCodeProxy(); proxy != nil && slices.Contains(apps, "claude") {
		for _, rt := range netwatch.RoutesVia(r.ctx, proxy, netwatch.ServiceDomains("claude"), httpTimeout) {
			out["claude"] = append(out["claude"], guard.Route{IP: rt.IP, Country: rt.Country, Via: "Claude Code proxy " + proxy.Host})
		}
	}
	r.routeMu.Lock()
	r.routes, r.routeAt, r.routeFP = out, time.Now(), fp
	r.routeMu.Unlock()
	return out
}

func NewRunner(ctx context.Context, cfg *config.Config) *Runner {
	return newRunner(ctx, cfg, procs.New(), false, os.Getpid())
}

// NewCommandRunner guards one command (zaslon run): ctl lists only its process
// tree, the config is used as given and never saved or re-read, and nothing
// system-wide (crash recovery, DNS cache) is touched.
func NewCommandRunner(ctx context.Context, cfg *config.Config, ctl procs.Controller) *Runner {
	return newRunner(ctx, cfg, ctl, true, 0)
}

func newRunner(ctx context.Context, cfg *config.Config, ctl procs.Controller, readOnly bool, self int) *Runner {
	r := &Runner{results: make(chan guard.ProbeResult, 4), geo: netwatch.NewGeo(), ctx: ctx, readOnly: readOnly}
	if st, err := os.Stat(ConfigPath()); err == nil {
		r.cfgMod = st.ModTime()
	}
	save, onNet := r.save, FlushDNSSoon
	if readOnly {
		save = func(*config.Config) error { return nil }
		onNet = nil
	} else {
		r.hold = loadCrashHold(ctl)
	}
	r.G = guard.New(cfg, guard.Deps{
		Fingerprint: netwatch.Fingerprint,
		StartProbe:  r.probe,
		Procs:       ctl,
		SaveConfig:  save,
		OnNetChange: onNet,
		Self:        self,
	})
	return r
}

func (r *Runner) probe(c *config.Config) {
	go func() {
		res := guard.ProbeResult{Started: time.Now()}
		var v6 netwatch.IPResult
		var err6 error = netwatch.ErrOffline
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			var v4 netwatch.IPResult
			v4, res.Err = netwatch.PublicIP(r.ctx, c.IPServices, httpTimeout, false, c.Need())
			res.IP, res.Votes, res.Others = v4.IP, v4.Votes, v4.Others
		}()
		if c.CheckIPv6 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				// One answer is enough here: the point is to see whether IPv6 goes around the VPN.
				v6, err6 = netwatch.PublicIP(r.ctx, c.IPv6Services, httpTimeout, true, 1)
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			res.Routes = r.checkRoutes(c)
			res.TimeZone = tz.Current()
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			res.NetID = netwatch.NetworkID()
			if c.DNSCheck != "off" {
				ctx, cancel := context.WithTimeout(r.ctx, httpTimeout)
				res.DNS = netwatch.DNSResolver(ctx)
				cancel()
			}
		}()
		wg.Wait()
		if res.Err == nil {
			res.Country = r.geo.Country(r.ctx, res.IP, httpTimeout)
		}
		if res.DNS != "" {
			res.DNSCountry = r.geo.Country(r.ctx, res.DNS, httpTimeout)
		}
		if err6 == nil {
			res.IP6 = v6.IP
			res.Country6 = r.geo.Country(r.ctx, v6.IP, httpTimeout)
		}
		select {
		case r.results <- res:
		case <-r.ctx.Done():
		}
	}()
}

func (r *Runner) save(c *config.Config) error {
	r.modMu.Lock()
	defer r.modMu.Unlock()
	err := config.Save(ConfigPath(), c)
	if st, e := os.Stat(ConfigPath()); e == nil {
		r.cfgMod = st.ModTime() // our own write is not an "edit" to reload
	}
	return err
}

func (r *Runner) reloadIfEdited(now time.Time) {
	r.modMu.Lock()
	st, err := os.Stat(ConfigPath())
	if err != nil || st.ModTime().Equal(r.cfgMod) {
		r.modMu.Unlock()
		return
	}
	r.cfgMod = st.ModTime()
	r.modMu.Unlock()
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return
	}
	c, err := config.Parse(data)
	if err != nil {
		Logf("config.yaml: %v", err)
		if r.OnConfigError != nil {
			r.OnConfigError(err)
		}
		return
	}
	Logf("config.yaml перечитан")
	r.G.SetConfig(now, c)
}

// Run blocks until ctx is cancelled, then un-freezes everything.
func (r *Runner) Run() {
	t := time.NewTicker(tick)
	defer t.Stop()
	cp := time.NewTicker(cfgPoll)
	defer cp.Stop()
	defer r.G.Shutdown()
	defer func() {
		if r.hold != nil { // quitting before the check finished: don't leave them frozen
			resumeRecs(r.hold.ctl, r.hold.recs)
			writeCrash(nil)
		}
	}()
	if power.Watch(
		func() {
			r.G.WillSleep(time.Now())
			Logf("компьютер засыпает: программы на паузе до проверки IP")
		},
		func() { r.G.Woke(time.Now()); Logf("компьютер проснулся: проверяю IP") },
	) {
		Logf("слежу за сном компьютера")
	}
	if !r.readOnly {
		go backupLoop(r.ctx, func() bool { return r.G.Snapshot(time.Now()).Config.ChatBackup })
	}
	changes := netwatch.Changes(r.ctx)
	last := time.Now()
	r.G.Step(last)
	for {
		if r.hold != nil && r.hold.release(r.G.Snapshot(time.Now())) {
			r.hold = nil
		}
		select {
		case <-r.ctx.Done():
			return
		case <-changes:
			// The OS said the network changed: react now, not on the next tick.
			// Route sockets can be chatty, so at most one extra step per 100 ms.
			if now := time.Now(); now.Sub(last) >= 100*time.Millisecond {
				r.G.Step(now)
				last = now
			}
		case now := <-t.C:
			r.G.Step(now)
			last = now
		case res := <-r.results:
			r.G.HandleProbe(time.Now(), res)
		case now := <-cp.C:
			if !r.readOnly {
				r.reloadIfEdited(now)
			}
		}
	}
}

// State is what `kordon status` reads from state.json.
type State struct {
	Updated   time.Time `json:"updated"`
	Status    string    `json:"status"`
	Line      string    `json:"line"`
	IP        string    `json:"ip"`
	Country   string    `json:"country"`
	Allowed   bool      `json:"allowed"`
	Apps      []string  `json:"running_apps"`
	Frozen    int       `json:"frozen"`
	PID       int       `json:"pid"`
	Paused    bool      `json:"paused"`
	ConfigLoc string    `json:"config"`
}

func WriteState(s State) {
	s.Updated = time.Now()
	s.PID = os.Getpid()
	s.ConfigLoc = ConfigPath()
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp := StatePath() + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, StatePath())
	}
}

func ReadState() (State, error) {
	var s State
	b, err := os.ReadFile(StatePath())
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}
