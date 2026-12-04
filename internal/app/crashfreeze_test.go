package app

import (
	"testing"

	"github.com/electronduke5/zaslon/internal/config"
	"github.com/electronduke5/zaslon/internal/guard"
	"github.com/electronduke5/zaslon/internal/procs"
)

type fakeCtl struct {
	procs   []procs.Proc
	frozen  map[int]bool
	resumed []int
}

func (f *fakeCtl) List() ([]procs.Proc, error) { return f.procs, nil }
func (f *fakeCtl) Freeze(p procs.Proc) error   { f.frozen[p.PID] = true; return nil }
func (f *fakeCtl) Resume(p procs.Proc) error {
	delete(f.frozen, p.PID)
	f.resumed = append(f.resumed, p.PID)
	return nil
}
func (f *fakeCtl) Close(procs.Proc) error { return nil }
func (f *fakeCtl) Kill(procs.Proc) error  { return nil }

func setupCrashTest(t *testing.T) *fakeCtl {
	t.Setenv("ZASLON_DIR", t.TempDir())
	cfg := config.Default()
	cfg.Apps = nil
	cfg.CustomApps = []config.CustomApp{{Name: "Calc", Match: []string{"calc"}}, {Name: "Notes", Match: []string{"notes"}}}
	if err := config.Save(ConfigPath(), cfg); err != nil {
		t.Fatal(err)
	}
	return &fakeCtl{frozen: map[int]bool{}, procs: []procs.Proc{
		{PID: 10, PPID: 1, Start: 100, Name: "calc"},
		{PID: 11, PPID: 10, Start: 101, Name: "helper"}, // child of calc: protected too
		{PID: 20, PPID: 1, Start: 200, Name: "notes"},
		{PID: 30, PPID: 1, Start: 300, Name: "other"},
	}}
}

func TestFreezeAfterCrashFreezesProtectedOnly(t *testing.T) {
	ctl := setupCrashTest(t)
	if n := FreezeAfterCrash(ctl, 999); n != 3 {
		t.Fatalf("froze %d, want 3", n)
	}
	if ctl.frozen[30] {
		t.Fatal("froze an unprotected process")
	}
	if got := len(readCrash()); got != 3 {
		t.Fatalf("recorded %d, want 3", got)
	}
}

func TestFreezeAfterCrashSkipsWhenPaused(t *testing.T) {
	ctl := setupCrashTest(t)
	WriteState(State{Paused: true})
	if n := FreezeAfterCrash(ctl, 999); n != 0 {
		t.Fatalf("froze %d while paused", n)
	}
}

func TestCrashHoldReleasesPerGroup(t *testing.T) {
	ctl := setupCrashTest(t)
	FreezeAfterCrash(ctl, 999)
	h := loadCrashHold(ctl)
	if h == nil {
		t.Fatal("no hold after crash")
	}
	// Still checking: nothing is released.
	starting := guard.Snapshot{Groups: []guard.GroupState{{Apps: []string{"Calc", "Notes"}, Status: guard.Starting}}}
	if h.release(starting) || len(ctl.resumed) != 0 {
		t.Fatalf("released before the check: %v", ctl.resumed)
	}
	// Calc's group is fine, Notes' group is frozen by the guard itself.
	mixed := guard.Snapshot{Groups: []guard.GroupState{
		{Apps: []string{"Calc"}, Status: guard.OK},
		{Key: "notes", Apps: []string{"Notes"}, Status: guard.Suspect},
	}}
	if !h.release(mixed) {
		t.Fatal("hold not done")
	}
	if ctl.frozen[10] || ctl.frozen[11] {
		t.Fatal("Calc not released though its group is OK")
	}
	if !ctl.frozen[20] {
		t.Fatal("Notes released though its group is not safe")
	}
	if len(readCrash()) != 0 {
		t.Fatal("crash file left behind")
	}
}

func TestResumeSkipsReusedPID(t *testing.T) {
	ctl := setupCrashTest(t)
	FreezeAfterCrash(ctl, 999)
	ctl.procs[0].Start = 555 // PID 10 now belongs to another process
	ReleaseCrashFrozen(ctl)
	for _, pid := range ctl.resumed {
		if pid == 10 {
			t.Fatal("resumed a reused PID")
		}
	}
}
