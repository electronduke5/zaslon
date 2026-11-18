package config

import (
	"path/filepath"
	"testing"
)

func TestProfilesSwitchKeepsEachProfilesEdits(t *testing.T) {
	c := Default()
	c.Allow = Allow{Countries: []string{"NL"}}
	if err := c.SaveProfile("Работа"); err != nil {
		t.Fatal(err)
	}
	c.Allow = Allow{Countries: []string{"NL", "DE", "FI"}}
	c.AppRules = map[string]Allow{"cursor": {Countries: []string{"US"}}}
	if err := c.SaveProfile("Личное"); err != nil {
		t.Fatal(err)
	}
	if c.ActiveProfile != "Личное" {
		t.Fatalf("active %q", c.ActiveProfile)
	}
	if err := c.SwitchProfile("работа"); err != nil { // case-insensitive
		t.Fatal(err)
	}
	if len(c.Allow.Countries) != 1 || c.Allow.Countries[0] != "NL" || len(c.AppRules) != 0 {
		t.Fatalf("work rules not loaded: %+v %+v", c.Allow, c.AppRules)
	}
	// An IP allowed while in "Работа" stays with it.
	c.Allow.AddIP("64.137.54.87")
	if err := c.SwitchProfile("Личное"); err != nil {
		t.Fatal(err)
	}
	if len(c.Allow.IPs) != 0 || c.AppRules["cursor"].Countries[0] != "US" {
		t.Fatalf("personal rules wrong: %+v %+v", c.Allow, c.AppRules)
	}
	_ = c.SwitchProfile("Работа")
	if len(c.Allow.IPs) != 1 {
		t.Fatalf("work lost its IP: %+v", c.Allow)
	}
}

func TestProfileRenameDelete(t *testing.T) {
	c := Default()
	_ = c.SaveProfile("A")
	_ = c.SaveProfile("B")
	if err := c.RenameProfile("B", "a"); err != ErrProfileExists {
		t.Fatalf("rename onto an existing name: %v", err)
	}
	if err := c.RenameProfile("B", "Дом"); err != nil || c.ActiveProfile != "Дом" {
		t.Fatalf("rename: %v active=%q", err, c.ActiveProfile)
	}
	if err := c.DeleteProfile("Дом"); err != nil || c.ActiveProfile != "" || len(c.Profiles) != 1 {
		t.Fatalf("delete: %v %+v", err, c)
	}
	if err := c.SwitchProfile("nope"); err != ErrNoSuchProfile {
		t.Fatal("switched to a missing profile")
	}
	if err := c.SaveProfile("   "); err != ErrProfileName {
		t.Fatal("empty name accepted")
	}
}

func TestProfilesSurviveSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	c := Default()
	c.Allow = Allow{Countries: []string{"NL"}, IPs: []string{"64.137.54.0/24"}}
	c.AppRules = map[string]Allow{"cursor": {Countries: []string{"US"}}}
	_ = c.SaveProfile("Работа: только NL")
	c.Allow = Allow{Countries: []string{"DE"}}
	_ = c.SaveProfile("Личное")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.ActiveProfile != "Личное" || len(got.Profiles) != 2 {
		t.Fatalf("profiles lost: %+v", got.Profiles)
	}
	w := got.Profiles[got.ProfileIndex("Работа: только NL")]
	if w.Allow.Countries[0] != "NL" || w.Allow.IPs[0] != "64.137.54.0/24" || w.AppRules["cursor"].Countries[0] != "US" {
		t.Fatalf("work profile mangled: %+v", w)
	}
}
