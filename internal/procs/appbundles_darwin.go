package procs

import (
	"os"
	"path/filepath"
	"strings"
)

func appDirs(home string) []string {
	return []string{"/Applications", filepath.Join(home, "Applications"), "/Applications/Utilities"}
}

// bundlePaths maps the bundle ids of the apps in the usual Applications
// folders to where each app is.
func bundlePaths(home string) map[string]string {
	out := map[string]string{}
	for _, dir := range appDirs(home) {
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !strings.HasSuffix(e.Name(), ".app") {
				continue
			}
			app := filepath.Join(dir, e.Name())
			if id := plistString(filepath.Join(app, "Contents", "Info.plist"), "CFBundleIdentifier"); id != "" {
				if _, ok := out[id]; !ok {
					out[id] = app
				}
			}
		}
	}
	return out
}

// appBundles lists the bundle ids of the apps in the usual Applications folders.
func appBundles(home string) map[string]bool {
	out := map[string]bool{}
	for id := range bundlePaths(home) {
		out[id] = true
	}
	return out
}

// AppPaths finds the .app of each preset that is on this computer: by its
// bundle id, or else by the .app name in its rule. Used for the apps' icons.
func AppPaths(home string) map[string]string {
	bundles := bundlePaths(home)
	out := map[string]string{}
	for _, p := range Presets {
		r := p.Darwin
		for _, b := range r.Bundles {
			if path := bundles[b]; path != "" {
				out[p.ID] = path
				break
			}
		}
		if out[p.ID] != "" || len(r.Bundles) > 0 {
			continue
		}
		for _, rp := range r.Paths {
			name := strings.Trim(rp, "/")
			if !strings.HasSuffix(name, ".app") || strings.Contains(name, "/") {
				continue
			}
			for _, dir := range appDirs(home) {
				if exists(filepath.Join(dir, name)) {
					out[p.ID] = filepath.Join(dir, name)
					break
				}
			}
		}
	}
	return out
}

// BundleOf returns the outermost .app an executable lives in, "" if none.
func BundleOf(exe string) string {
	if i := strings.Index(exe, ".app/"); i > 0 {
		return exe[:i+4]
	}
	return ""
}
