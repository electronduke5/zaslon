package guard

import "testing"

func TestOneFailedCheckIsRetriedBeforeOffline(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.BlockWhenOffline = true
	h.offline() // slow resolver
	h.want(OK)
	if h.p.frozen[claude.PID] || h.had(EvOffline) {
		t.Fatal("frozen or announced offline after a single failed check")
	}
	h.step(OfflineRetry)
	h.probe("64.137.54.87", "NL") // the retry gets through
	h.want(OK)
	if h.had(EvOffline) {
		t.Fatal("offline announced though the retry succeeded")
	}
}

func TestTwoFailedChecksMeanOffline(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.BlockWhenOffline = true
	h.offline()
	h.step(OfflineRetry)
	h.offline()
	h.want(Suspect)
	if !h.p.frozen[claude.PID] || !h.had(EvOffline) {
		t.Fatal("not offline after two failed checks")
	}
}
