package procs

import (
	"os"
	"path/filepath"
	"strings"
)

// appBundles lists the bundle ids of the apps in the usual Applications folders.
func appBundles(home string) map[string]bool {
	out := map[string]bool{}
	for _, dir := range []string{"/Applications", filepath.Join(home, "Applications"), "/Applications/Utilities"} {
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !strings.HasSuffix(e.Name(), ".app") {
				continue
			}
			if id := plistString(filepath.Join(dir, e.Name(), "Contents", "Info.plist"), "CFBundleIdentifier"); id != "" {
				out[id] = true
			}
		}
	}
	return out
}
