//go:build darwin || linux

package procs

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A stand-in for a terminal agent (Claude Code, Codex are Node/Ink apps): raw
// mode, mouse reporting on, reads keys and prints what it has so far.
const readerJS = `
process.stdin.setRawMode(true);
process.stdout.write("\x1b[?1000h\x1b[?1006hREADY\r\n");
let buf = "";
process.stdin.on("data", (d) => {
  buf += d.toString();
  process.stdout.write("BUF:" + buf + "\r\n");
  if (buf.includes("q")) { process.stdout.write("\x1b[?1000l\x1b[?1006l"); process.exit(0); }
});
`

type termJob struct {
	out   *lockedBuf
	in    io.Writer
	job   Proc
	shell Proc
	stop  func()
}

// startReader runs an interactive zsh in a pseudo-terminal with the reader
// above as its foreground job.
func startReader(t *testing.T) termJob {
	t.Helper()
	if os.Getenv("ZASLON_JOB_TEST") == "" {
		t.Skip("set ZASLON_JOB_TEST=1 to run (needs zsh, script and node)")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found")
	}
	js := filepath.Join(t.TempDir(), "reader.js")
	if err := os.WriteFile(js, []byte(readerJS), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-q", "/dev/null", "/bin/zsh", "-f", "-i"}
	if _, err := os.Stat("/proc"); err == nil {
		args = []string{"-q", "-c", "/bin/zsh -f -i", "/dev/null"}
	}
	cmd := exec.Command("script", args...)
	in, _ := cmd.StdinPipe()
	out := &lockedBuf{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	time.Sleep(500 * time.Millisecond)
	fmt.Fprintf(in, "%s %s\n", node, js)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(out.String(), "READY") {
			all, _ := New().List()
			for _, p := range all {
				if strings.Contains(p.Path, "node") && jobShell(p.PID) == p.PPID && p.PPID != 0 {
					for _, s := range all {
						if s.PID == p.PPID {
							return termJob{out, in, p, s, func() {
								_ = syscall.Kill(p.PID, syscall.SIGKILL)
								_ = cmd.Process.Kill()
								_ = cmd.Wait()
							}}
						}
					}
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	t.Fatalf("reader didn't start; terminal said: %q", out.String())
	return termJob{}
}

// typed sends keys and reports whether the reader received all of them.
func (j termJob) typed(t *testing.T, keys string) bool {
	t.Helper()
	before := strings.Count(j.out.String(), "BUF:")
	_, _ = io.WriteString(j.in, keys)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s := j.out.String()
		if strings.Count(s, "BUF:") > before && strings.Contains(s, keys) {
			return true
		}
		time.Sleep(30 * time.Millisecond)
	}
	return false
}

func (j termJob) check(t *testing.T) {
	t.Helper()
	if in, _ := procInfo(j.job.PID); in.stopped {
		t.Fatal("agent still stopped")
	}
	if sh, _ := procInfo(j.shell.PID); sh.stopped {
		t.Fatal("shell left stopped")
	}
	if !j.typed(t, "abc") {
		t.Fatalf("typing doesn't reach the agent after unfreeze; terminal: %q", j.out.String())
	}
	if s := j.out.String(); strings.Contains(s, "suspended") {
		t.Fatalf("shell noticed the freeze: %q", s)
	}
}

// The usual case: only the agent is protected (Claude Code in Terminal).
func TestInputAfterFreeze(t *testing.T) {
	j := startReader(t)
	defer j.stop()
	if !j.typed(t, "x") {
		t.Fatal("no input even before freezing")
	}
	c := New()
	for i := 0; i < 3; i++ { // several drops in a row
		if err := c.Freeze(j.job); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		if err := c.Resume(j.job); err != nil {
			t.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	j.check(t)
}

// Keys typed while the agent is frozen arrive once it runs again.
func TestInputTypedWhileFrozen(t *testing.T) {
	j := startReader(t)
	defer j.stop()
	c := New()
	if err := c.Freeze(j.job); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	_, _ = io.WriteString(j.in, "zz")
	time.Sleep(500 * time.Millisecond)
	if err := c.Resume(j.job); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if !strings.Contains(j.out.String(), "BUF:zz") {
		t.Fatalf("keys typed while frozen were lost: %q", j.out.String())
	}
	j.check(t)
}

// Orca / VS Code: the terminal's shell is protected too (a child of the app),
// so the guard freezes both and resumes them children first.
func TestInputAfterFreezeWithShell(t *testing.T) {
	j := startReader(t)
	defer j.stop()
	c := New()
	both := []Proc{j.shell, j.job} // the order Filter gives: by PID
	for _, p := range both {
		if err := c.Freeze(p); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(time.Second)
	for _, p := range ChildrenFirst(both) {
		if err := c.Resume(p); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(300 * time.Millisecond)
	j.check(t)
}

// What children-first resuming prevents: the shell running again first.
func TestShellResumedFirstIsNoticed(t *testing.T) {
	j := startReader(t)
	defer j.stop()
	_ = syscall.Kill(j.shell.PID, syscall.SIGSTOP)
	_ = syscall.Kill(j.job.PID, syscall.SIGSTOP)
	time.Sleep(time.Second)
	_ = syscall.Kill(j.shell.PID, syscall.SIGCONT)
	time.Sleep(500 * time.Millisecond)
	_ = syscall.Kill(j.job.PID, syscall.SIGCONT)
	time.Sleep(300 * time.Millisecond)
	t.Logf("shell first: suspended=%v, input works=%v",
		strings.Contains(j.out.String(), "suspended"), j.typed(t, "abc"))
}
