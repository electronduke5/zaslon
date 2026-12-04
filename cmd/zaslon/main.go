// Zaslon freezes chosen apps the moment your network or public IP changes,
// and closes them if an allowed IP doesn't come back.
//
//	zaslon                 start in the menu bar / tray
//	zaslon status          what's going on right now
//	zaslon allow [IP|CC]   allow the current IP, a given IP/subnet or a country
//	zaslon config          print the config path
//	zaslon autostart on|off
//	zaslon headless        run without a tray icon (servers, Linux without a tray)
//	zaslon version
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofrs/flock"

	"github.com/electronduke5/zaslon/internal/app"
	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/guard"
	"github.com/electronduke5/zaslon/internal/netwatch"
	"github.com/electronduke5/zaslon/internal/ui"
	"github.com/electronduke5/zaslon/internal/update"
	"github.com/electronduke5/zaslon/internal/window"
)

var version = "dev"

func main() {
	if len(os.Args) > 2 && os.Args[1] == execHelper {
		runExecHelper(os.Args[2:]) // zaslon run's child: never returns on success
		return
	}
	attachConsole()
	if len(os.Args) > 1 {
		if err := cli(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "zaslon:", err)
			os.Exit(1)
		}
		return
	}
	run(true)
}

func setupLang(cfg *config.Config) {
	ui.Lang = app.Language(cfg.Language)
	config.CommentLang = ui.Lang
}

func run(tray bool) {
	if err := os.MkdirAll(app.Dir(), 0o755); err != nil {
		fatal(err)
	}
	ui.Lang = app.Language("auto")
	if supervise() {
		return
	}
	// One instance only. A second one (double-click, autostart) just says where the first is.
	lock := flock.New(app.LockPath())
	// After an update the old version may still be exiting: wait a little for the lock.
	ok := false
	for i := 0; i < 10 && !ok; i++ {
		if ok, _ = lock.TryLock(); !ok {
			time.Sleep(500 * time.Millisecond)
		}
	}
	if !ok {
		if data, err := os.ReadFile(app.ConfigPath()); err == nil {
			if c, err := config.Parse(data); err == nil {
				setupLang(c)
			}
		}
		app.Notify(ui.T("already.t"), ui.T("already.b"))
		return // exit 0: launchd must not restart us for this
	}
	defer lock.Unlock()

	// The comment language of a fresh config.yaml follows the system.
	ui.Lang = app.Language("auto")
	config.CommentLang = ui.Lang
	cfg, created, err := config.Load(app.ConfigPath())
	if err != nil {
		app.Logf("config.yaml: %v - default settings are used", err)
		app.Notify(ui.T("cfg.error.t"), ui.T("cfg.error.b", err))
		cfg = config.Default()
	}
	setupLang(cfg)
	if created && os.Getenv("ZASLON_DIR") == "" {
		// First start: run at login by default, it's a kill switch after all.
		_ = app.SetAutostart(true)
	}
	app.Logf("Zaslon %s started", version)
	update.Cleanup()

	ctx, cancel := context.WithCancel(context.Background())
	r := app.NewRunner(ctx, cfg)
	r.OnConfigError = func(err error) { app.Notify(ui.T("cfg.error.t"), ui.T("cfg.error.b", err)) }
	stats := app.LoadStats()
	srv := &ui.Server{G: r.G, Stats: stats, Version: version}
	if err := srv.Start(ctx); err != nil {
		app.Logf("panel server: %v", err)
	}
	srv.StartExt(ctx)

	done := make(chan struct{})
	go func() { r.Run(); close(done) }()
	go app.PingLoop(ctx, version, func() bool { return r.G.Snapshot(time.Now()).Config.UsagePing == "on" })
	go func() {
		// Notice a /stop in the bot, so the panel doesn't show a dead link.
		for ctx.Err() == nil {
			if app.TG.IsLinked() {
				c, cancel := context.WithTimeout(ctx, 15*time.Second)
				app.TG.Refresh(c)
				cancel()
			}
			select {
			case <-ctx.Done():
			case <-time.After(30 * time.Minute):
			}
		}
	}()
	stop := func() {
		cancel()
		<-done // Run un-freezes everything before returning
		app.Logf("Zaslon stopped")
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	if !tray {
		r.G.OnChange(func(snap guard.Snapshot, evs []guard.Event) {
			stats.Record(snap.Counters, time.Now())
			ui.HeadlessRender(snap, evs)
		})
		<-sig
		stop()
		return
	}
	t := &ui.Tray{G: r.G, Version: version, OnQuit: stop, UpdateCheck: cfg.UpdateCheck, Stats: stats}
	srv.UpdateAvailable, srv.UpdateInfo, srv.InstallUpdate = t.UpdateAvailable, t.UpdateInfo, t.InstallUpdate
	srv.OpenPanel = ui.OpenPanel
	t.Onboarding = srv.OnboardingPending
	go func() {
		<-sig
		stop()
		os.Exit(0)
	}()
	t.Run()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "zaslon:", err)
	os.Exit(1)
}

func cli(args []string) error {
	// Read, never create: the first start of the app itself must see a missing
	// config, that's how it knows to turn on autostart and allow the current IP.
	cfg := config.Default()
	if data, err := os.ReadFile(app.ConfigPath()); err == nil {
		if cfg, err = config.Parse(data); err != nil {
			return fmt.Errorf("%s: %w", app.ConfigPath(), err)
		}
	}
	setupLang(cfg)
	switch args[0] {
	case "status":
		return status()
	case "allow":
		return allow(cfg, args[1:])
	case "profile":
		return profileCmd(cfg, args[1:])
	case "run":
		code, err := runCommand(cfg, args[1:])
		if err != nil {
			return err
		}
		os.Exit(code)
		return nil
	case "backup":
		return backupCmd(args[1:])
	case "config":
		fmt.Println(app.ConfigPath())
		return nil
	case "autostart":
		if len(args) < 2 || (args[1] != "on" && args[1] != "off") {
			return errors.New("usage: zaslon autostart on|off")
		}
		return app.SetAutostart(args[1] == "on")
	case "headless":
		run(false)
		return nil
	case "update":
		return selfUpdate()
	case "panel":
		page := ""
		if len(args) > 1 {
			page = args[1]
		}
		return openPanel(page)
	case "popover":
		return runPopover()
	case "version", "--version", "-v":
		fmt.Println("zaslon", version)
		return nil
	case "help", "--help", "-h":
		fmt.Print(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
}

const usage = `Zaslon - kill switch for apps: freezes them when your network or IP changes.

  zaslon                 start in the menu bar / tray
  zaslon status          current IP, country and state
  zaslon allow           allow the current IP
  zaslon allow 1.2.3.4   allow an IP or a subnet (1.2.3.0/24)
  zaslon allow NL        allow a country
  zaslon run -- CMD ...  run a command and freeze it when the VPN drops
                         (--allow NL,DE to set what's allowed, --close to close it)
  zaslon profile         list rule profiles (* marks the active one)
  zaslon profile NAME    switch to a profile
  zaslon profile save NAME | delete NAME
  zaslon backup          copy Claude Code / Codex / Claude desktop chats now
  zaslon backup dir      print the backup folder
  zaslon config          print the config file path
  zaslon autostart on|off
  zaslon panel           open the Zaslon panel
  zaslon update          install the latest version
  zaslon headless        run without a tray icon
  zaslon version

https://github.com/electronduke5/zaslon
`

func status() error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	geo := netwatch.NewGeo()
	r, err := netwatch.PublicIP(ctx, config.DefaultIPServices, 4*time.Second, false, 2)
	if err != nil {
		fmt.Println("IP:      -", "(offline)")
	} else {
		fmt.Println("IP:     ", ui.IPWithCountry(r.IP, geo.Country(ctx, r.IP, 4*time.Second)))
		if len(r.Others) > 0 {
			fmt.Println("         other services say:", strings.Join(r.Others, ", "))
		}
	}
	if r6, err := netwatch.PublicIP(ctx, config.DefaultIPv6Services, 4*time.Second, true, 1); err == nil {
		fmt.Println("IPv6:   ", ui.IPWithCountry(r6.IP, geo.Country(ctx, r6.IP, 4*time.Second)))
	}
	s, err := app.ReadState()
	running := err == nil && processAlive(s.PID) && time.Since(s.Updated) < 24*time.Hour
	if !running {
		fmt.Println("Zaslon:  not running")
	} else {
		fmt.Println("Zaslon: ", s.Line)
		if len(s.Apps) > 0 {
			fmt.Println("Apps:   ", strings.Join(s.Apps, ", "))
		}
	}
	fmt.Println("Config: ", app.ConfigPath())
	return nil
}

func allow(cfg *config.Config, args []string) error {
	var what string
	switch {
	case len(args) == 0:
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		r, err := netwatch.PublicIP(ctx, cfg.IPServices, 4*time.Second, false, cfg.Need())
		if err != nil {
			return errors.New("no internet - nothing to allow")
		}
		cfg.Allow.AddIP(r.IP)
		what = r.IP
		if r6, err := netwatch.PublicIP(ctx, cfg.IPv6Services, 4*time.Second, true, 1); err == nil && cfg.CheckIPv6 {
			cfg.Allow.AddIP(r6.IP)
			what += ", " + r6.IP
		}
	case len(args[0]) == 2 && !strings.ContainsAny(args[0], ".:/"):
		cfg.Allow.AddCountry(args[0])
		what = strings.ToUpper(args[0])
	default:
		if _, err := config.ParseIPOrNet(args[0]); err != nil {
			return err
		}
		cfg.Allow.AddIP(args[0])
		what = args[0]
	}
	if err := config.Save(app.ConfigPath(), cfg); err != nil {
		return err
	}
	fmt.Println("allowed:", what)
	return nil
}

// profileCmd edits config.yaml; a running Zaslon picks the change up by itself.
func profileCmd(cfg *config.Config, args []string) error {
	var err error
	switch {
	case len(args) == 0:
		if len(cfg.Profiles) == 0 {
			fmt.Println("no profiles yet: zaslon profile save NAME stores the current rules")
		}
		for _, p := range cfg.Profiles {
			mark := " "
			if p.Name == cfg.ActiveProfile {
				mark = "*"
			}
			fmt.Printf("%s %s  countries: %s  ips: %d  app rules: %d\n", mark, p.Name,
				strings.Join(p.Allow.Countries, ","), len(p.Allow.IPs), len(p.AppRules))
		}
		return nil
	case args[0] == "save" && len(args) > 1:
		err = cfg.SaveProfile(strings.Join(args[1:], " "))
	case args[0] == "delete" && len(args) > 1:
		err = cfg.DeleteProfile(strings.Join(args[1:], " "))
	default:
		err = cfg.SwitchProfile(strings.Join(args, " "))
	}
	if err != nil {
		return err
	}
	if err := config.Save(app.ConfigPath(), cfg); err != nil {
		return err
	}
	fmt.Println("active profile:", cfg.ActiveProfile)
	return nil
}

func selfUpdate() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	rel, err := update.Latest(ctx)
	if err != nil {
		return err
	}
	if !update.Newer(version, rel.Version()) {
		fmt.Println("zaslon", version, "is the latest version")
		return nil
	}
	fmt.Println("installing", rel.Version(), "…")
	restart, err := update.Install(ctx, rel, nil)
	if err != nil {
		return err
	}
	fmt.Println("installed", rel.Version())
	// A running instance still runs the old code: stop it politely (it un-freezes
	// apps on the way out) and start the new one.
	if s, err := app.ReadState(); err == nil && processAlive(s.PID) {
		if stopProcess(s.PID) {
			return restart()
		}
		fmt.Println("restart Zaslon (Quit in the menu and open it again) to use it")
	}
	return nil
}

// runPopover is the tray window: Zaslon starts it hidden and sends it "toggle"
// lines on stdin when the icon is clicked. Not for people, so not in usage.
func runPopover() error {
	p, err := ui.ReadPanelInfo()
	if err != nil {
		return errors.New("Zaslon is not running")
	}
	return window.Popover(p.URL+"pop.html?t="+p.Token, os.Stdin)
}

// openPanel shows the running Zaslon's panel in a window (or the browser on Linux).
func openPanel(page string) error {
	p, err := ui.ReadPanelInfo()
	if err != nil {
		return errors.New("Zaslon is not running - start it first")
	}
	url := p.URL + "?t=" + p.Token
	if page != "" && !strings.ContainsAny(page, "?#&/") {
		url += "#" + page
	}
	if err := window.Open(url, "Zaslon", ui.T("panel.close"), ui.T("panel.quit")); err != nil {
		return app.OpenURL(url)
	}
	return nil
}
