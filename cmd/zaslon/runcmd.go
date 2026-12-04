package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/electronduke5/zaslon/internal/app"
	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/guard"
	"github.com/electronduke5/zaslon/internal/procs"
	"github.com/electronduke5/zaslon/internal/ui"
)

const runUsage = `usage: zaslon run [--allow NL,DE,1.2.3.0/24] [--close] -- command [args...]

Runs the command and guards it like an app: with a disallowed IP the command
and everything it started are frozen, and continue when the VPN is back.
The rules come from config.yaml (allow, keep_frozen, grace...); --allow
replaces the allowed countries and IPs for this run, --close closes the
command if the allowed IP doesn't come back within the grace period.
The exit code is the command's own.`

// runCommand implements "zaslon run". It returns the command's exit code.
func runCommand(cfg *config.Config, args []string) (int, error) {
	cfg = cfg.Clone()
	var allowFlag string
	for len(args) > 0 && args[0] != "--" && strings.HasPrefix(args[0], "--") {
		switch {
		case args[0] == "--close":
			cfg.KeepFrozen = false
			args = args[1:]
		case args[0] == "--allow" && len(args) > 1:
			allowFlag, args = args[1], args[2:]
		case strings.HasPrefix(args[0], "--allow="):
			allowFlag, args = strings.TrimPrefix(args[0], "--allow="), args[1:]
		case args[0] == "--help":
			fmt.Println(runUsage)
			return 0, nil
		default:
			return 2, fmt.Errorf("unknown option %s\n\n%s", args[0], runUsage)
		}
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return 2, errors.New(runUsage)
	}
	if allowFlag != "" {
		cfg.Allow = config.Allow{}
		for _, v := range strings.Split(allowFlag, ",") {
			v = strings.TrimSpace(v)
			switch {
			case v == "":
			case len(v) == 2 && !strings.ContainsAny(v, ".:/"):
				cfg.Allow.AddCountry(v)
			default:
				if _, err := config.ParseIPOrNet(v); err != nil {
					return 2, err
				}
				cfg.Allow.AddIP(v)
			}
		}
	}
	if cfg.Allow.IsEmpty() {
		return 2, errors.New("nothing is allowed yet: run `zaslon allow` on the VPN, or pass --allow NL")
	}

	name := strings.TrimSuffix(strings.ToLower(filepath.Base(args[0])), ".exe")
	cfg.Apps, cfg.AppRules = nil, nil
	cfg.CustomApps = []config.CustomApp{{Name: name, Match: []string{procs.TreeMarker}}}

	if _, err := exec.LookPath(args[0]); err != nil {
		return 127, err
	}
	cmd := commandFor(args)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Ctrl+C reaches the command directly (same process group); we only wait.
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sig)
	if err := cmd.Start(); err != nil {
		return 127, err
	}

	ctl := procs.Tree(procs.New(), cmd.Process.Pid)
	ctx, cancel := context.WithCancel(context.Background())
	r := app.NewCommandRunner(ctx, cfg, ctl)
	say := func(s string) { fmt.Fprintln(os.Stderr, "zaslon:", s) }
	var frozen atomic.Bool
	r.G.OnChange(func(s guard.Snapshot, evs []guard.Event) {
		frozen.Store(s.Frozen > 0)
		for _, e := range evs {
			switch e.Kind {
			case guard.EvFrozen, guard.EvResumed, guard.EvBlocked, guard.EvUnblocked, guard.EvOffline, guard.EvOnline, guard.EvIPChanged:
				say(ui.EventLine(e))
			}
		}
	})
	done := make(chan struct{})
	go func() { r.Run(); close(done) }()

	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	// killTree ends the command and everything it started. A frozen process
	// can't handle a signal, and resuming it would let it run unprotected.
	killTree := func() {
		ps, _ := ctl.List()
		for _, p := range ps {
			_ = ctl.Kill(p)
		}
	}
	var err error
	interrupts := 0
	for {
		select {
		case err = <-waited:
		case s := <-sig:
			if !frozen.Load() {
				if s != os.Interrupt { // Ctrl+C already reached the command itself
					_ = cmd.Process.Signal(s)
				}
				continue
			}
			if s == os.Interrupt && interrupts == 0 {
				interrupts++
				say(ui.T("run.ctrlc"))
				continue
			}
			killTree()
			continue
		}
		break
	}
	cancel()
	select { // Run resumes anything frozen before returning
	case <-done:
	case <-time.After(3 * time.Second):
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exit):
		if st, ok := exit.Sys().(syscall.WaitStatus); ok && st.Signaled() {
			return 128 + int(st.Signal()), nil
		}
		return exit.ExitCode(), nil
	}
	return 1, err
}
