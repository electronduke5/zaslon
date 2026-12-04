package procs

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Installed reports whether a preset's app seems to be on this computer: an
// .app bundle its macOS rule names, or a command-line tool by name in the
// usual folders. A guess for the panel's short list, never used for matching;
// it may say false for an app installed somewhere unusual (Windows: always
// false, the list there relies on running and seen apps).
func Installed(p Preset, home string) bool {
	return InstalledAll(home)[p.ID]
}

// InstalledAll checks every preset at once (the apps' bundle ids are read once).
func InstalledAll(home string) map[string]bool {
	bundles := appBundles(home)
	out := map[string]bool{}
	for _, p := range Presets {
		if installed(p, home, bundles) {
			out[p.ID] = true
		}
	}
	return out
}

func installed(p Preset, home string, bundles map[string]bool) bool {
	switch runtime.GOOS {
	case "darwin":
		return installedDarwin(p.Darwin, home, bundles)
	case "linux":
		return installedLinux(p.Linux, home)
	}
	return false
}

func binDirs(home string) []string {
	dirs := filepath.SplitList(os.Getenv("PATH"))
	// An app started by launchd or a desktop session has a short PATH.
	for _, d := range []string{".local/bin", ".npm-global/bin", ".bun/bin", ".volta/bin", ".cargo/bin", "bin"} {
		dirs = append(dirs, filepath.Join(home, d))
	}
	return append(dirs, "/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/snap/bin")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hasCommand(names []string, home string) bool {
	for _, n := range names {
		if strings.ContainsAny(n, `/\`) || n == "" {
			continue
		}
		for _, d := range binDirs(home) {
			if exists(filepath.Join(d, n)) {
				return true
			}
		}
	}
	return false
}

func installedDarwin(r Rule, home string, bundles map[string]bool) bool {
	if len(r.Bundles) > 0 {
		// The bundle decides, as in matching: the Codex app may sit in a
		// folder named ChatGPT.app.
		for _, b := range r.Bundles {
			if bundles[b] {
				return true
			}
		}
		return hasCommand(r.Names, home)
	}
	for _, p := range r.Paths {
		name := strings.Trim(p, "/")
		if !strings.HasSuffix(name, ".app") || strings.Contains(name, "/") {
			continue
		}
		for _, dir := range []string{"/Applications", filepath.Join(home, "Applications"), "/Applications/Utilities"} {
			if exists(filepath.Join(dir, name)) {
				return true
			}
		}
	}
	return hasCommand(r.Names, home)
}

func installedLinux(r Rule, home string) bool {
	for _, p := range r.Paths {
		if strings.HasPrefix(p, "/") && exists(strings.TrimSuffix(p, "/")) {
			return true
		}
	}
	return hasCommand(r.Names, home)
}
