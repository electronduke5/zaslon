package procs

// TreeMarker is the name the root of a Tree is listed under, so a rule
// matching exactly that name picks the root, and Filter adds its children.
const TreeMarker = "\x00zaslon-run-root"

// Tree is a Controller that only sees one process (root) and what it starts:
// zaslon run guards a single command, not every process of that name.
func Tree(c Controller, root int) Controller { return &tree{Controller: c, root: root} }

type tree struct {
	Controller
	root int
}

func (t *tree) List() ([]Proc, error) {
	all, err := t.Controller.List()
	if err != nil {
		return nil, err
	}
	children := map[int][]int{}
	byPID := map[int]Proc{}
	for _, p := range all {
		byPID[p.PID] = p
		if p.PPID != p.PID {
			children[p.PPID] = append(children[p.PPID], p.PID)
		}
	}
	r, ok := byPID[t.root]
	if !ok {
		return nil, nil // the command has exited
	}
	r.Name = TreeMarker
	out := []Proc{r}
	seen := map[int]bool{t.root: true}
	for q := children[t.root]; len(q) > 0; q = q[1:] {
		pid := q[0]
		if seen[pid] {
			continue
		}
		seen[pid] = true
		out = append(out, byPID[pid])
		q = append(q, children[pid]...)
	}
	return out, nil
}
