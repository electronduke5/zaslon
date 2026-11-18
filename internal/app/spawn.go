package app

import "os/exec"

// Spawn starts a helper (notification, `open`, the panel window) and reaps it
// when it exits. A bare cmd.Start() leaves a zombie behind for every call; over
// a day of notifications and link clicks that ran into the per-user process
// limit on macOS, after which the system refused to start any program.
func Spawn(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
