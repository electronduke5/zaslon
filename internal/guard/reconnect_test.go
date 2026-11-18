package guard

import (
	"testing"
	"time"
)

// A: "will sleep" arrived but "woke" never did (lost event, cancelled sleep).
// The guard must not stay deaf to every check forever.
func TestLostWakeEventDoesNotHangProtection(t *testing.T) {
	h := okHarness(t)
	h.g.WillSleep(h.now)
	for i := 0; i < 60; i++ { // 30 s of normal steps: the computer is clearly awake
		h.step(500 * time.Millisecond)
	}
	h.probe("64.137.54.87", "NL")
	h.want(OK)
}

// B: a check started on the old network (VPN on) answers after the VPN
// dropped. Its good answer must not release the apps on the new network.
func TestAnswerFromPreviousNetworkIsIgnored(t *testing.T) {
	h := okHarness(t)
	h.step(10 * time.Second) // starts a check
	started := h.now
	h.fp = "en0=192.168.0.10" // VPN interface gone
	h.step(500 * time.Millisecond)
	h.want(Suspect)
	h.g.HandleProbe(h.now, ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, Started: started})
	h.want(Suspect)
	if !h.p.frozen[claude.PID] {
		t.Fatal("released by an answer from the previous network")
	}
	// A check made on the new network decides.
	h.step(0)
	h.g.HandleProbe(h.now, ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, Started: h.now})
	h.want(OK)
}

// C: after a wake, the old pre-sleep check answers after the new one started.
func TestPreSleepAnswerAfterNewCheckStartedIsIgnored(t *testing.T) {
	h := okHarness(t)
	h.step(10 * time.Second)
	old := h.now
	h.g.WillSleep(h.now)
	h.now = h.now.Add(time.Hour)
	h.g.Woke(h.now)
	h.step(0) // the fresh check starts
	h.g.HandleProbe(h.now, ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, Started: old})
	h.want(Suspect)
}

// After a network change a new check starts at once, without waiting for the
// one still in flight from the old network.
func TestNetworkChangeStartsFreshCheckImmediately(t *testing.T) {
	h := okHarness(t)
	h.step(10 * time.Second) // check in flight
	before := h.probes
	h.fp = "en0=192.168.0.10"
	h.step(100 * time.Millisecond)
	if h.probes == before {
		t.Fatal("no fresh check after the network changed")
	}
}

// A network that keeps changing must not starve every check forever.
func TestFlappingNetworkStillGetsDecided(t *testing.T) {
	h := okHarness(t)
	decided := false
	for i := 0; i < 8; i++ {
		started := h.now
		h.fp = map[bool]string{true: "en0=192.168.0.10", false: "en0=192.168.0.10,utun6=172.19.0.1"}[i%2 == 0]
		h.step(500 * time.Millisecond)
		h.g.HandleProbe(h.now, ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, Started: started})
		if h.status() == OK {
			decided = true
		}
	}
	if !decided {
		t.Fatal("every answer was dropped while the network kept changing")
	}
}
