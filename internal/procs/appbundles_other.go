//go:build !darwin

package procs

func appBundles(string) map[string]bool { return nil }

// AppPaths: app icons are only looked up on macOS.
func AppPaths(string) map[string]string { return nil }

// BundleOf: no app bundles outside macOS.
func BundleOf(string) string { return "" }
