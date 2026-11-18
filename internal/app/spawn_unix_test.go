//go:build !windows

package app

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// A reaped child is gone from the process table; an unreaped one stays a zombie
// and still answers signal 0.
func TestSpawnLeavesNoZombie(t *testing.T) {
	cmd := exec.Command("/usr/bin/true")
	if err := Spawn(cmd); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	deadline := time.Now().Add(3 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pid %d still in the process table (zombie): %v", pid, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// The bug it guards against: Start without Wait keeps the zombie.
func TestStartWithoutWaitKeepsZombie(t *testing.T) {
	cmd := exec.Command("/usr/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()
	time.Sleep(300 * time.Millisecond)
	if err := syscall.Kill(cmd.Process.Pid, 0); err != nil {
		t.Fatalf("expected a zombie, got %v", err)
	}
}
