package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ef1m03/kordon/internal/app"
	"github.com/ef1m03/kordon/internal/procs"
)

// The Apps page lists first what matters on this computer: apps that are
// protected, running, installed, or were seen running before. The rest of the
// presets wait under "Show all".

const installedTTL = 5 * time.Minute

type appList struct {
	mu        sync.Mutex
	installed map[string]bool
	at        time.Time
	busy      bool
	seen      map[string]bool
}

func seenAppsPath() string { return filepath.Join(app.Dir(), "seen-apps.json") }

func newAppList() *appList {
	l := &appList{installed: map[string]bool{}, seen: map[string]bool{}}
	if b, err := os.ReadFile(seenAppsPath()); err == nil {
		var ids []string
		if json.Unmarshal(b, &ids) == nil {
			for _, id := range ids {
				l.seen[id] = true
			}
		}
	}
	l.refresh()
	return l
}

// refresh looks at the disk again in the background; the page uses the last answer.
func (l *appList) refresh() {
	l.mu.Lock()
	if l.busy {
		l.mu.Unlock()
		return
	}
	l.busy = true
	l.mu.Unlock()
	go func() {
		home, _ := os.UserHomeDir()
		got := procs.InstalledAll(home)
		l.mu.Lock()
		l.installed, l.at, l.busy = got, time.Now(), false
		l.mu.Unlock()
	}()
}

// marks returns which preset ids are installed and seen, noting the running ones as seen.
func (l *appList) marks(running map[string]bool) (installed, seen map[string]bool) {
	l.mu.Lock()
	stale := time.Since(l.at) > installedTTL
	changed := false
	for id := range running {
		if _, ok := procs.PresetByID(id); ok && !l.seen[id] {
			l.seen[id] = true
			changed = true
		}
	}
	installed = l.installed
	seen = make(map[string]bool, len(l.seen))
	var ids []string
	for id := range l.seen {
		seen[id] = true
		ids = append(ids, id)
	}
	l.mu.Unlock()
	if changed {
		if b, err := json.Marshal(ids); err == nil {
			_ = os.WriteFile(seenAppsPath(), b, 0o600)
		}
	}
	if stale {
		l.refresh()
	}
	return installed, seen
}
