package procs

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

type cached struct {
	start      int64
	path, args string
}

type osController struct {
	mu      sync.Mutex
	cache   map[int]cached    // pid -> exec path; keyed with start time so a reused pid is re-read
	bundles map[string]string // app bundle path -> bundle id
}

func New() Controller { return &osController{cache: map[int]cached{}, bundles: map[string]string{}} }

// appRoot is the outermost "….app" in an executable path: helpers inside
// Frameworks/ belong to the app that ships them.
func appRoot(path string) string {
	i := strings.Index(path, ".app/")
	if i < 0 {
		return ""
	}
	return path[:i+len(".app")]
}

// bundleOf reads CFBundleIdentifier from the app's Info.plist, cached per app.
// Called with c.mu held.
func (c *osController) bundleOf(path string) string {
	root := appRoot(path)
	if root == "" {
		return ""
	}
	if id, ok := c.bundles[root]; ok {
		return id
	}
	id := plistString(filepath.Join(root, "Contents", "Info.plist"), "CFBundleIdentifier")
	c.bundles[root] = id
	return id
}

// plistString finds a string value in an XML or binary plist. Binary plists
// are converted with plutil, which is always there on macOS.
func plistString(file, key string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	if bytes.HasPrefix(b, []byte("bplist")) {
		out, err := exec.Command("/usr/bin/plutil", "-extract", key, "raw", "-o", "-", file).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	k := []byte("<key>" + key + "</key>")
	i := bytes.Index(b, k)
	if i < 0 {
		return ""
	}
	rest := b[i+len(k):]
	j := bytes.Index(rest, []byte("<string>"))
	e := bytes.Index(rest, []byte("</string>"))
	if j < 0 || e < j {
		return ""
	}
	return strings.TrimSpace(string(rest[j+len("<string>") : e]))
}

func (c *osController) List() ([]Proc, error) {
	kps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	seen := make(map[int]bool, len(kps))
	out := make([]Proc, 0, len(kps))
	for i := range kps {
		kp := &kps[i]
		pid := int(kp.Proc.P_pid)
		if pid <= 0 {
			continue
		}
		seen[pid] = true
		start := startUsec(kp)
		ce, ok := c.cache[pid]
		if !ok || ce.start != start {
			// procargs2 is readable for our own user's processes, which is what we protect.
			path, args := procArgs(pid)
			ce = cached{start: start, path: path, args: args}
			c.cache[pid] = ce
		}
		name := filepath.Base(ce.path)
		if ce.path == "" {
			name = unix.ByteSliceToString(kp.Proc.P_comm[:])
		}
		p := Proc{PID: pid, PPID: int(kp.Eproc.Ppid), Start: start, Name: name, Path: ce.path, Bundle: c.bundleOf(ce.path)}
		if isInterpreter(name) {
			p.Args = ce.args
		}
		out = append(out, p)
	}
	for pid := range c.cache {
		if !seen[pid] {
			delete(c.cache, pid)
		}
	}
	return out, nil
}

func startUsec(kp *unix.KinfoProc) int64 {
	return kp.Proc.P_starttime.Sec*1_000_000 + int64(kp.Proc.P_starttime.Usec)
}

// send signals p unless its PID now belongs to another process. macOS has no
// pidfd, so a reuse between the check and the signal is still possible, but
// that window is microseconds instead of the whole freeze.
func send(p Proc, sig syscall.Signal) error {
	if p.Start != 0 {
		kp, err := unix.SysctlKinfoProc("kern.proc.pid", p.PID)
		if err != nil || int(kp.Proc.P_pid) != p.PID || startUsec(kp) != p.Start {
			return nil // gone, or the PID was reused
		}
	}
	return signal(p.PID, sig)
}

// procArgs reads kern.procargs2: argc (int32), exec path, NUL padding, argv..., env...
func procArgs(pid int) (path, args string) {
	buf, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil || len(buf) < 4 {
		return "", ""
	}
	argc := int(binary.LittleEndian.Uint32(buf[:4]))
	rest := buf[4:]
	i := bytes.IndexByte(rest, 0)
	if i < 0 {
		return "", ""
	}
	path = string(rest[:i])
	rest = rest[i:]
	for len(rest) > 0 && rest[0] == 0 {
		rest = rest[1:]
	}
	var argv []string
	for n := 0; n < argc && len(rest) > 0; n++ {
		j := bytes.IndexByte(rest, 0)
		if j < 0 {
			j = len(rest)
		}
		argv = append(argv, string(rest[:j]))
		if j == len(rest) {
			break
		}
		rest = rest[j+1:]
	}
	return path, joinArgs(argv)
}

func joinArgs(argv []string) string {
	var b bytes.Buffer
	for i, a := range argv {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(a)
	}
	return b.String()
}

func infoOf(kp *unix.KinfoProc) pinfo {
	return pinfo{
		name:    unix.ByteSliceToString(kp.Proc.P_comm[:]),
		ppid:    int(kp.Eproc.Ppid),
		pgid:    int(kp.Eproc.Pgid),
		tty:     kp.Eproc.Tdev != -1 && kp.Eproc.Tdev != 0,
		stopped: kp.Proc.P_stat == 4, // SSTOP
	}
}

func procInfo(pid int) (pinfo, bool) {
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || int(kp.Proc.P_pid) != pid {
		return pinfo{}, false
	}
	return infoOf(kp), true
}

// stoppedChild reports whether a child of ppid other than except is stopped.
func stoppedChild(ppid, except int) bool {
	kps, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return false
	}
	for i := range kps {
		kp := &kps[i]
		if pid := int(kp.Proc.P_pid); pid != except && int(kp.Eproc.Ppid) == ppid && kp.Proc.P_stat == 4 {
			return true
		}
	}
	return false
}
