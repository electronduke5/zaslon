// Package tz tells the system time zone and which countries use it.
//
// A site sees the browser's time zone. Moscow time with a German IP gives the
// VPN away to anyone who looks, so Zaslon warns when they don't match.
package tz

import (
	_ "embed"
	"os"
	"strings"
)

// zone.tab from the IANA tz database (public domain): country code, coordinates, zone.
//
//go:embed zone.tab
var zoneTab string

var byZone = func() map[string][]string {
	m := map[string][]string{}
	for _, line := range strings.Split(zoneTab, "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) >= 3 {
			m[f[2]] = append(m[f[2]], f[0])
		}
	}
	// Renamed zones that a system may still use.
	for old, cur := range map[string]string{"Europe/Kiev": "Europe/Kyiv", "Asia/Calcutta": "Asia/Kolkata",
		"Asia/Saigon": "Asia/Ho_Chi_Minh", "Asia/Katmandu": "Asia/Kathmandu", "Asia/Rangoon": "Asia/Yangon",
		"America/Buenos_Aires": "America/Argentina/Buenos_Aires", "Europe/Nicosia": "Asia/Nicosia"} {
		if _, ok := m[old]; !ok {
			m[old] = m[cur]
		}
	}
	return m
}()

// Countries lists the ISO codes of the countries that use a zone ("" if unknown).
func Countries(zone string) []string { return byZone[zone] }

// Mismatch reports whether a zone is clearly not used in country cc.
// Unknown zones (UTC, Etc/GMT+3) and unknown countries are not a mismatch.
func Mismatch(zone, cc string) bool {
	cs := byZone[zone]
	if len(cs) == 0 || len(cc) != 2 {
		return false
	}
	for _, c := range cs {
		if strings.EqualFold(c, cc) {
			return false
		}
	}
	return true
}

// Current is the system time zone, read afresh each time, so a change in the
// system settings is seen without restarting. "" if it can't be told.
func Current() string {
	if z := os.Getenv("TZ"); z != "" && !strings.HasPrefix(z, ":") && strings.Contains(z, "/") {
		return z
	}
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		if i := strings.Index(target, "zoneinfo/"); i >= 0 {
			return target[i+len("zoneinfo/"):]
		}
	}
	if b, err := os.ReadFile("/etc/timezone"); err == nil { // Debian and friends
		return strings.TrimSpace(string(b))
	}
	return "" // Windows: not supported yet
}
