//go:build !darwin && !linux

package power

// Windows: no hook yet; the guard notices a wake by the clock jump.
func watch(willSleep, woke func()) bool { return false }
