package guard

import (
	"testing"
	"time"

	"github.com/electronduke5/zaslon/internal/config"
)

func frozenHarness(t *testing.T) *harness {
	h := okHarness(t)
	h.step(time.Second)
	h.probe("95.24.1.1", "RU")
	h.want(Suspect)
	return h
}

func TestClosePolitelyUsesSigterm(t *testing.T) {
	h := frozenHarness(t)
	h.g.cfg.KeepFrozen = false
	h.g.cfg.ClosePolitely = true
	h.step(21 * time.Second)
	h.want(Blocked)
	if !h.p.closed[claude.PID] {
		t.Fatal("not asked to close politely")
	}
	h.step(6 * time.Second)
	if !h.p.killed[claude.PID] {
		t.Fatal("not killed after close_timeout")
	}
}

func TestKeepFrozenIsTheDefault(t *testing.T) {
	if !config.Default().KeepFrozen {
		t.Fatal("keep_frozen must be on by default")
	}
}

func TestKeepFrozenNeverCloses(t *testing.T) {
	h := frozenHarness(t) // default config: keep_frozen
	h.step(10 * time.Minute)
	h.want(Suspect)
	if h.p.killed[claude.PID] || h.p.closed[claude.PID] || !h.p.frozen[claude.PID] {
		t.Fatal("closed or un-frozen with keep_frozen")
	}
	h.probe("64.137.54.87", "NL")
	h.want(OK)
	if h.p.frozen[claude.PID] {
		t.Fatal("not resumed when the IP came back")
	}
}

func TestCloseNow(t *testing.T) {
	h := frozenHarness(t)
	h.g.CloseNow(h.now)
	h.want(Blocked)
	if !h.p.killed[claude.PID] {
		t.Fatal("not closed by CloseNow")
	}
}

func TestCloseNowLeavesHealthyAppsAlone(t *testing.T) {
	h := okHarness(t)
	h.g.CloseNow(h.now)
	h.want(OK)
	if h.p.killed[claude.PID] {
		t.Fatal("CloseNow closed an app that may run")
	}
}
