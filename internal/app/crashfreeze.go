package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/guard"
	"github.com/electronduke5/zaslon/internal/procs"
)

// When the guarded process dies, the supervisor freezes the protected apps at
// once (FreezeAfterCrash) instead of letting them run unprotected until the new
// process has checked the IP. It writes what it froze to crash-frozen.json; the
// new process releases each app once its group is known to be safe
// (crashHold.release), and the supervisor releases everything if it gives up
// restarting (ReleaseCrashFrozen), so apps are never left frozen for good.
//
// The same file covers apps the dead process had frozen itself: they are still
// stopped, matched by the rules, so the supervisor records them too.

type crashRec struct {
	PID   int    `json:"pid"`
	Start int64  `json:"start"`
	App   string `json:"app"`
}

func crashPath() string { return filepath.Join(Dir(), "crash-frozen.json") }

func readCrash() []crashRec {
	var recs []crashRec
	if b, err := os.ReadFile(crashPath()); err == nil {
		_ = json.Unmarshal(b, &recs)
	}
	return recs
}

func writeCrash(recs []crashRec) {
	if len(recs) == 0 {
		_ = os.Remove(crashPath())
		return
	}
	b, _ := json.Marshal(recs)
	tmp := crashPath() + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, crashPath())
	}
}

// FreezeAfterCrash freezes every protected app's process (self, the supervisor,
// and its children are skipped) and records them. Nothing is frozen while the
// user has paused protection. Returns how many processes it froze.
func FreezeAfterCrash(ctl procs.Controller, self int) int {
	if st, err := ReadState(); err == nil && st.Paused {
		return 0
	}
	cfg, _, err := config.Load(ConfigPath())
	if err != nil || cfg == nil {
		cfg = config.Default()
	}
	all, err := ctl.List()
	if err != nil {
		return 0
	}
	recs := readCrash()
	seen := map[int]bool{}
	for _, r := range recs {
		seen[r.PID] = true
	}
	n := 0
	for _, p := range procs.Filter(all, procs.Targets(cfg), self) {
		if ctl.Freeze(p) != nil {
			continue
		}
		n++
		if !seen[p.PID] {
			recs = append(recs, crashRec{PID: p.PID, Start: p.Start, App: p.App})
		}
	}
	writeCrash(recs)
	return n
}

// ReleaseCrashFrozen resumes everything FreezeAfterCrash recorded.
func ReleaseCrashFrozen(ctl procs.Controller) int {
	recs := readCrash()
	n := resumeRecs(ctl, recs)
	writeCrash(nil)
	return n
}

// resumeRecs resumes recorded processes that are still the same process
// (same PID and start time), so a reused PID is never touched.
func resumeRecs(ctl procs.Controller, recs []crashRec) int {
	if len(recs) == 0 {
		return 0
	}
	all, err := ctl.List()
	if err != nil {
		return 0
	}
	byPID := map[int]procs.Proc{}
	for _, p := range all {
		byPID[p.PID] = p
	}
	var todo []procs.Proc
	for _, r := range recs {
		p, ok := byPID[r.PID]
		if !ok || (r.Start != 0 && p.Start != 0 && p.Start != r.Start) {
			continue
		}
		todo = append(todo, p)
	}
	n := 0
	for _, p := range procs.ChildrenFirst(todo) {
		if ctl.Resume(p) == nil {
			n++
		}
	}
	return n
}

// crashHold is the new process's side: it holds the apps the supervisor froze
// until their group has a verdict.
type crashHold struct {
	ctl  procs.Controller
	recs []crashRec
}

func loadCrashHold(ctl procs.Controller) *crashHold {
	recs := readCrash()
	if len(recs) == 0 {
		return nil
	}
	Logf("после сбоя заморожено процессов: %d, жду проверки IP", len(recs))
	return &crashHold{ctl: ctl, recs: recs}
}

// release looks at the guard's state. An app whose group is OK (or protection
// is paused, or the app is no longer protected) is resumed; an app whose group
// is frozen or blocked is left to the guard, which now freezes or closes it
// itself. Starting groups keep their apps frozen. Returns true when done.
func (h *crashHold) release(s guard.Snapshot) bool {
	status := map[string]guard.Status{}
	for _, gr := range s.Groups {
		for _, name := range gr.Apps {
			status[name] = gr.Status
		}
	}
	var keep, resume []crashRec
	for _, r := range h.recs {
		st, protected := status[r.App]
		switch {
		case s.Paused() || !protected || st == guard.OK:
			resume = append(resume, r)
		case st == guard.Starting:
			keep = append(keep, r)
		default: // Suspect or Blocked: the guard owns these processes now
		}
	}
	if n := resumeRecs(h.ctl, resume); n > 0 {
		Logf("после сбоя разморожено процессов: %d", n)
	}
	h.recs = keep
	writeCrash(keep)
	return len(keep) == 0
}
