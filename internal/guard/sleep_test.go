package guard

import (
	"testing"
	"time"
)

func okHarness(t *testing.T) *harness {
	h := newHarness(t, "64.137.54.87")
	h.step(0)
	h.probe("64.137.54.87", "NL")
	h.want(OK)
	return h
}

func TestSleepFreezesUntilFreshCheckAfterWake(t *testing.T) {
	h := okHarness(t)
	h.g.WillSleep(h.now)
	if !h.p.frozen[claude.PID] {
		t.Fatal("claude not frozen before sleep")
	}
	if h.had(EvFrozen) {
		t.Fatal("a routine sleep hold must not notify")
	}
	// A night passes; nothing is closed while asleep.
	h.now = h.now.Add(8 * time.Hour)
	h.g.Woke(h.now)
	h.step(0)
	if h.p.closed[claude.PID] {
		t.Fatal("closed on wake: the sleep counted as grace")
	}
	h.want(Suspect)
	h.probe("64.137.54.87", "NL")
	h.want(OK)
	if h.p.frozen[claude.PID] {
		t.Fatal("claude still frozen after a good check")
	}
}

func TestProbeFromBeforeSleepIsIgnored(t *testing.T) {
	h := okHarness(t)
	h.step(time.Minute) // starts a check
	h.g.WillSleep(h.now)
	h.now = h.now.Add(time.Hour)
	h.g.Woke(h.now)
	// The check started before the sleep reports the old, good address.
	h.probe("64.137.54.87", "NL")
	h.want(Suspect)
	h.step(0) // a fresh check starts
	h.probe("64.137.54.87", "NL")
	h.want(OK)
}

func TestWakeOnHomeIPKeepsFrozenThenCloses(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.KeepFrozen = false
	h.g.WillSleep(h.now)
	h.now = h.now.Add(time.Hour)
	h.g.Woke(h.now)
	h.step(0)
	h.probe("95.24.1.1", "RU") // Wi-Fi up, VPN not yet
	h.want(Suspect)
	if !h.p.frozen[claude.PID] {
		t.Fatal("claude resumed on a home IP")
	}
	h.step(h.g.cfg.Grace.D() + time.Second)
	h.want(Blocked)
}

func TestMissedSleepDetectedByClockJump(t *testing.T) {
	h := okHarness(t)
	h.step(time.Second)
	h.step(2 * time.Hour) // no WillSleep: the OS said nothing
	if !h.p.frozen[claude.PID] {
		t.Fatal("not held after a clock jump")
	}
	h.want(Suspect)
	h.probe("64.137.54.87", "NL")
	h.want(OK)
}

func TestSleepWhilePausedFreezesNothing(t *testing.T) {
	h := okHarness(t)
	h.g.Pause(h.now, time.Hour)
	h.g.WillSleep(h.now)
	if h.p.frozen[claude.PID] {
		t.Fatal("froze while paused")
	}
}

func TestNetChangeCallsHook(t *testing.T) {
	h := okHarness(t)
	called := make(chan struct{}, 4)
	h.g.d.OnNetChange = func() { called <- struct{}{} }
	h.step(time.Second) // same network: no call
	h.fp = "en0=10.0.0.5,utun7=172.19.0.1"
	h.step(time.Second)
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("OnNetChange not called after a network change")
	}
	select {
	case <-called:
		t.Fatal("called more than once")
	case <-time.After(100 * time.Millisecond):
	}
}
