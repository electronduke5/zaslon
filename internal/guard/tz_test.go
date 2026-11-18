package guard

import "testing"

func tzProbe(h *harness, zone string) {
	h.g.HandleProbe(h.now, ProbeResult{IP: "64.137.54.87", Country: "NL", Votes: 2, TimeZone: zone})
}

func TestTimeZoneMismatchWarnsOnceButDoesNotFreeze(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	tzProbe(h, "Europe/Moscow")
	h.want(OK)
	if h.p.frozen[claude.PID] {
		t.Fatal("a time zone warning must not freeze anything")
	}
	if s := h.g.Snapshot(h.now); !s.TZMismatch || s.TimeZone != "Europe/Moscow" {
		t.Fatalf("snapshot %+v", s)
	}
	n := 0
	for _, e := range h.events {
		if e.Kind == EvTimeZone {
			n++
		}
	}
	h.step(0)
	tzProbe(h, "Europe/Moscow")
	m := 0
	for _, e := range h.events {
		if e.Kind == EvTimeZone {
			m++
		}
	}
	if n != 1 || m != 1 {
		t.Fatalf("warned %d then %d times, want once", n, m)
	}
}

func TestTimeZoneMatchingCountry(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	tzProbe(h, "Europe/Amsterdam")
	if h.g.Snapshot(h.now).TZMismatch || h.had(EvTimeZone) {
		t.Fatal("Amsterdam fits NL")
	}
}

func TestTimeZoneCheckOff(t *testing.T) {
	h := okHarness(t)
	h.g.cfg.TimezoneCheck = "off"
	h.step(0)
	tzProbe(h, "Europe/Moscow")
	if h.g.Snapshot(h.now).TZMismatch || h.had(EvTimeZone) {
		t.Fatal("warned with timezone_check: off")
	}
}

func TestTimeZoneFixedClearsWarning(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	tzProbe(h, "Europe/Moscow")
	h.step(0)
	tzProbe(h, "Europe/Amsterdam") // changed in system settings, no restart
	if h.g.Snapshot(h.now).TZMismatch {
		t.Fatal("warning stays after the zone was fixed")
	}
}

func TestTimeZoneNotWarnedWhileIPNotAllowed(t *testing.T) {
	h := okHarness(t)
	h.step(0)
	h.g.HandleProbe(h.now, ProbeResult{IP: "95.24.1.1", Country: "RU", Votes: 2, TimeZone: "Europe/Berlin"})
	if h.g.Snapshot(h.now).TZMismatch || h.had(EvTimeZone) {
		t.Fatal("time zone warned while the IP itself is not allowed")
	}
}
