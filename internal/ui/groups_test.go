package ui

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/procs"
)

func TestSetGroup(t *testing.T) {
	c := config.Default()
	c.Apps = []string{"claude", "slack"}
	setGroup(c, "work", true)
	for _, id := range []string{"claude", "slack", "zoom", "figma", "notion"} {
		if !slices.Contains(c.Apps, id) {
			t.Fatalf("%s missing after group_on: %v", id, c.Apps)
		}
	}
	if !slices.Contains(c.SiteGroups, "work") {
		t.Fatal("work sites not turned on")
	}
	setGroup(c, "work", true) // twice: no duplicates
	if n := len(slices.DeleteFunc(slices.Clone(c.Apps), func(s string) bool { return s != "zoom" })); n != 1 {
		t.Fatalf("zoom listed %d times", n)
	}
	setGroup(c, "work", false)
	if !slices.Equal(c.Apps, []string{"claude"}) || len(c.SiteGroups) != 0 {
		t.Fatalf("after group_off: apps %v sites %v", c.Apps, c.SiteGroups)
	}
	setGroup(c, "ai", true) // AI has no sites of its own: those are built into the extension
	if len(c.SiteGroups) != 0 {
		t.Fatalf("ai added to site groups: %v", c.SiteGroups)
	}
}

func TestEveryPresetHasACategory(t *testing.T) {
	known := map[string]bool{}
	for _, c := range procs.Categories {
		known[c.ID] = true
	}
	for _, p := range procs.Presets {
		if p.Browser != (p.Cat == "") || (!p.Browser && !known[p.Cat]) {
			t.Errorf("%s: category %q", p.ID, p.Cat)
		}
	}
}

func TestExtStateSites(t *testing.T) {
	s, _, g := startServer(t)
	g.Update(time.Now(), func(c *config.Config) { c.SiteGroups = []string{"crypto"} })
	w := httptest.NewRecorder()
	s.extState(w, httptest.NewRequest("GET", "/ext/v1/state", nil))
	var got struct{ Sites []string }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got.Sites, "binance.com") || slices.Contains(got.Sites, "upwork.com") {
		t.Fatalf("sites %v", got.Sites)
	}
}
