package procs

import "testing"

type listOnly struct{ ps []Proc }

func (l listOnly) List() ([]Proc, error) { return l.ps, nil }
func (listOnly) Freeze(Proc) error       { return nil }
func (listOnly) Resume(Proc) error       { return nil }
func (listOnly) Close(Proc) error        { return nil }
func (listOnly) Kill(Proc) error         { return nil }

func TestTreeSeesOnlyTheCommand(t *testing.T) {
	base := listOnly{[]Proc{
		{PID: 1, PPID: 0, Name: "launchd"},
		{PID: 50, PPID: 1, Name: "zsh"},
		{PID: 60, PPID: 50, Name: "zaslon"},
		{PID: 70, PPID: 60, Name: "node"}, // the command (claude is a node script)
		{PID: 71, PPID: 70, Name: "bash"}, // its tool shell
		{PID: 72, PPID: 71, Name: "curl"}, // what the shell runs
		{PID: 80, PPID: 50, Name: "node"}, // another node elsewhere: not ours
	}}
	ps, _ := Tree(base, 70).List()
	got := map[int]bool{}
	for _, p := range ps {
		got[p.PID] = true
	}
	if len(ps) != 3 || !got[70] || !got[71] || !got[72] {
		t.Fatalf("tree = %+v", ps)
	}
	if ps[0].Name != TreeMarker {
		t.Fatal("root not marked")
	}
	// The marker rule plus Filter picks the whole tree.
	f := Filter(ps, []Target{{ID: "claude", Name: "claude", Rule: Rule{Names: []string{TreeMarker}}}}, 0)
	if len(f) != 3 {
		t.Fatalf("filter = %+v", f)
	}
}

func TestTreeAfterExit(t *testing.T) {
	ps, err := Tree(listOnly{[]Proc{{PID: 1}}}, 70).List()
	if err != nil || len(ps) != 0 {
		t.Fatalf("got %v %v", ps, err)
	}
}
