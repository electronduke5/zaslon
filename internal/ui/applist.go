package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/electronduke5/zaslon/internal/app"
	"github.com/electronduke5/zaslon/internal/appicon"
	"github.com/electronduke5/zaslon/internal/procs"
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
	paths     map[string]string // preset id -> its .app, for the icon
	ran       map[string]string // .apps seen in running processes
	icons     map[string][]byte // rendered icons by .app path
}

func seenAppsPath() string { return filepath.Join(app.Dir(), "seen-apps.json") }

func newAppList() *appList {
	l := &appList{installed: map[string]bool{}, seen: map[string]bool{}, paths: map[string]string{}, ran: map[string]string{}, icons: map[string][]byte{}}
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
		paths := procs.AppPaths(home)
		l.mu.Lock()
		l.installed, l.at, l.busy = got, time.Now(), false
		if paths != nil {
			l.paths = paths
		}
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

// noteRunning remembers the .app each running protected app lives in, so an
// app outside the Applications folders gets its icon too.
func (l *appList) noteRunning(ps []procs.Proc) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, p := range ps {
		if b := procs.BundleOf(p.Path); b != "" && l.ran[p.AppID] == "" {
			l.ran[p.AppID] = b
		}
	}
}

// iconPath is the .app whose icon stands for the app, "" if unknown.
func (l *appList) iconPath(id string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if p := l.paths[id]; p != "" {
		return p
	}
	return l.ran[id]
}

// icon renders (once) the app's icon as a PNG.
func (l *appList) icon(id string) []byte {
	path := l.iconPath(id)
	if path == "" {
		return nil
	}
	l.mu.Lock()
	b, ok := l.icons[path]
	l.mu.Unlock()
	if ok {
		return b
	}
	b, _ = appicon.PNG(path, 128)
	l.mu.Lock()
	l.icons[path] = b
	l.mu.Unlock()
	return b
}
