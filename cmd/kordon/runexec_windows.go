package main

import "os/exec"

// Windows has no exec(): the command starts directly and is frozen at the
// first check, a fraction of a second later.
const execHelper = "__exec"

func runExecHelper(args []string) {}

func commandFor(args []string) *exec.Cmd { return exec.Command(args[0], args[1:]...) }
