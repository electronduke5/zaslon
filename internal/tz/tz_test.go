package tz

import "testing"

func TestMismatch(t *testing.T) {
	cases := []struct {
		zone, cc string
		want     bool
	}{
		{"Europe/Moscow", "DE", true},
		{"Europe/Moscow", "RU", false},
		{"Europe/Berlin", "DE", false},
		{"Europe/Berlin", "de", false},
		{"America/New_York", "US", false},
		{"Europe/Kiev", "UA", false}, // old name
		{"UTC", "DE", false},
		{"Etc/GMT-3", "DE", false},
		{"Europe/Moscow", "", false},
	}
	for _, c := range cases {
		if got := Mismatch(c.zone, c.cc); got != c.want {
			t.Errorf("Mismatch(%q, %q) = %v, want %v", c.zone, c.cc, got, c.want)
		}
	}
}

func TestCurrentOnThisMachine(t *testing.T) {
	if z := Current(); z != "" && Countries(z) == nil {
		t.Logf("zone %q not in zone.tab (alias?)", z)
	}
}
