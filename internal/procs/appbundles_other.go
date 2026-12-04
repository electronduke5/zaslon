//go:build !darwin

package procs

func appBundles(string) map[string]bool { return nil }
