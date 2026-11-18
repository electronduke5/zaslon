//go:build darwin || linux

package procs

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Terminal agents (Claude Code, Codex...) run as a job of an interactive shell.
// A plain SIGSTOP on them is seen by that shell: it prints "suspended", takes the
// terminal back and leaves the agent in the background, with the agent's mouse
// mode still on, so the prompt fills with escape codes. To keep the shell from
// noticing, its job is frozen only after the shell itself is frozen, and on resume
// the job runs again before the shell does: by the time the shell looks, there is
// no stop to report. The shell never reaches the network, so freezing it is safe.
//
// Resume is stateless (it looks at the live process table), so it also releases
// the shell after a crash of the process that froze it.

// pinfo is what job control needs to know about a process.
type pinfo struct {
	name    string
	ppid    int
	pgid    int
	tty     bool
	stopped bool
}

var shells = map[string]bool{
	"zsh": true, "bash": true, "fish": true, "sh": true, "dash": true, "ksh": true,
	"tcsh": true, "csh": true, "nu": true, "pwsh": true, "elvish": true, "xonsh": true,
}

func isShell(name string) bool {
	return shells[strings.TrimPrefix(filepath.Base(name), "-")] // "-zsh" is a login shell
}

// jobShell returns the PID of the interactive shell that runs p as a job, or 0.
// A shell with job control puts each job in its own process group, so a child
// in the shell's own group (a script, Claude Code's bash tool) doesn't count.
func jobShell(pid int) int {
	me, ok := procInfo(pid)
	if !ok || !me.tty || me.ppid <= 1 {
		return 0
	}
	sh, ok := procInfo(me.ppid)
	if !ok || !sh.tty || !isShell(sh.name) || sh.pgid == me.pgid {
		return 0
	}
	return me.ppid
}

func (c *osController) Freeze(p Proc) error {
	if sh := jobShell(p.PID); sh != 0 {
		_ = signal(sh, syscall.SIGSTOP)
	}
	return send(p, syscall.SIGSTOP)
}

func (c *osController) Resume(p Proc) error {
	sh := jobShell(p.PID)
	if err := send(p, syscall.SIGCONT); err != nil {
		return err
	}
	if sh != 0 {
		releaseShell(sh, p.PID)
	}
	return nil
}

// releaseShell continues the shell once the job has left the stopped state and
// none of the shell's other children is still frozen (a pipeline is several).
func releaseShell(sh, job int) {
	for i := 0; i < 50; i++ { // up to ~250 ms
		if in, ok := procInfo(job); !ok || !in.stopped {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if in, ok := procInfo(sh); !ok || !in.stopped || stoppedChild(sh, job) {
		return
	}
	_ = signal(sh, syscall.SIGCONT)
}
