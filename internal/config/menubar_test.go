package config

import "testing"

func TestMenuBar(t *testing.T) {
	for in, want := range map[string]string{"ip": "dot,flag,ip", "country": "dot,flag", "icon": "dot", "": "dot,flag,ip",
		"ip, flag": "flag,ip", "flag": "flag", "junk": "dot"} {
		if got := normalizeMenuBar(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
	c := Default()
	c.SetMenuPart("ip", false)
	c.SetMenuPart("dot", false)
	if c.MenuBar != "flag" || !c.MenuShows("flag") || c.MenuShows("dot") {
		t.Fatalf("flag only: %q", c.MenuBar)
	}
	c.SetMenuPart("flag", false) // the last one: the dot comes back
	if c.MenuBar != "dot" {
		t.Fatalf("nothing left: %q", c.MenuBar)
	}
}
