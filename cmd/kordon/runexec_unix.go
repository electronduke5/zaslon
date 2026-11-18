//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// execHelper is "zaslon __exec CMD...": it stops itself, and once Zaslon has
// checked the IP and lets it go, becomes CMD (same PID). So the command never
// runs a single instruction before the check.
const execHelper = "__exec"

func runExecHelper(args []string) {
	_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
	path, err := exec.LookPath(args[0])
	if err != nil {
		os.Stderr.WriteString("zaslon: " + err.Error() + "\n")
		os.Exit(127)
	}
	err = syscall.Exec(path, args, os.Environ())
	os.Stderr.WriteString("zaslon: " + err.Error() + "\n")
	os.Exit(126)
}

// commandFor starts CMD through the helper, stopped before it runs.
func commandFor(args []string) *exec.Cmd {
	self, err := os.Executable()
	if err != nil {
		return exec.Command(args[0], args[1:]...)
	}
	return exec.Command(self, append([]string{execHelper}, args...)...)
}
