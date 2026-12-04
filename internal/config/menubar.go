package config

import "strings"

// What sits in the menu bar next to Zaslon (macOS; on Windows and Linux the
// flag and IP go into the icon and its tooltip): any of "dot" (the colored
// status dot), "flag" and "ip", comma-separated in `menubar`.
var MenuParts = []string{"dot", "flag", "ip"}

// normalizeMenuBar turns old single values into the list and drops unknown
// parts. Something always stays visible: with nothing left, the dot.
func normalizeMenuBar(v string) string {
	switch strings.TrimSpace(v) {
	case "", "ip":
		return "dot,flag,ip"
	case "country":
		return "dot,flag"
	case "icon":
		return "dot"
	}
	has := map[string]bool{}
	for _, p := range strings.Split(v, ",") {
		has[strings.ToLower(strings.TrimSpace(p))] = true
	}
	var out []string
	for _, p := range MenuParts {
		if has[p] {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return "dot"
	}
	return strings.Join(out, ",")
}

// MenuShows reports whether part is shown in the menu bar.
func (c *Config) MenuShows(part string) bool {
	for _, p := range strings.Split(normalizeMenuBar(c.MenuBar), ",") {
		if p == part {
			return true
		}
	}
	return false
}

// SetMenuPart turns one part on or off. Turning off the last one leaves the dot.
func (c *Config) SetMenuPart(part string, on bool) {
	var out []string
	for _, p := range MenuParts {
		if p == part && on || p != part && c.MenuShows(p) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{"dot"}
	}
	c.MenuBar = strings.Join(out, ",")
}
