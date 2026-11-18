//go:build darwin || linux

package procs

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type lockedBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuf) Write(p []byte) (int, error) { l.mu.Lock(); defer l.mu.Unlock(); return l.b.Write(p) }
func (l *lockedBuf) String() string              { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

// startJob runs an interactive zsh in a pseudo-terminal (via script(1)) with
// `sleep` as its foreground job and returns the shell output and the job.
func startJob(t *testing.T) (*lockedBuf, Proc, func()) {
	if os.Getenv("ZASLON_JOB_TEST") == "" {
		t.Skip("set ZASLON_JOB_TEST=1 to run (needs zsh and script)")
	}
	args := []string{"-q", "/dev/null", "/bin/zsh", "-f", "-i"}
	if _, err := os.Stat("/proc"); err == nil { // util-linux script
		args = []string{"-q", "-c", "/bin/zsh -f -i", "/dev/null"}
	}
	cmd := exec.Command("script", args...)
	in, _ := cmd.StdinPipe()
	out := &lockedBuf{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	stop := func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }
	time.Sleep(500 * time.Millisecond)
	_, _ = in.Write([]byte("sleep 300\n"))
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		all, _ := New().List()
		for _, p := range all {
			if p.Name == "sleep" && jobShell(p.PID) != 0 {
				if sh, _ := procInfo(p.PPID); isShell(sh.name) {
					return out, p, func() { _ = syscall.Kill(p.PID, syscall.SIGKILL); stop() }
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	stop()
	t.Fatalf("no sleep job found; shell said: %q", out.String())
	return nil, Proc{}, nil
}

func TestPlainStopIsNoticedByShell(t *testing.T) {
	out, p, stop := startJob(t)
	defer stop()
	_ = syscall.Kill(p.PID, syscall.SIGSTOP)
	time.Sleep(700 * time.Millisecond)
	_ = syscall.Kill(p.PID, syscall.SIGCONT)
	if !strings.Contains(out.String(), "suspended") {
		t.Fatalf("expected the shell to report the stop, got %q", out.String())
	}
}

func TestFreezeJobUnnoticedByShell(t *testing.T) {
	out, p, stop := startJob(t)
	defer stop()
	c := New()
	if err := c.Freeze(p); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	if in, _ := procInfo(p.PID); !in.stopped {
		t.Fatal("job not frozen")
	}
	if err := c.Resume(p); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	if in, _ := procInfo(p.PID); in.stopped {
		t.Fatal("job still stopped")
	}
	if sh, _ := procInfo(p.PPID); sh.stopped {
		t.Fatal("shell left stopped")
	}
	if s := out.String(); strings.Contains(s, "suspended") {
		t.Fatalf("shell noticed the freeze: %q", s)
	}
}
