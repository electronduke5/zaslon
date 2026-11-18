package procs

import (
	"os"
	"testing"
)

func TestAppRoot(t *testing.T) {
	for in, want := range map[string]string{
		"/Applications/Visual Studio Code.app/Contents/Frameworks/Code Helper.app/Contents/MacOS/Code Helper": "/Applications/Visual Studio Code.app",
		"/opt/homebrew/bin/codex": "",
	} {
		if got := appRoot(in); got != want {
			t.Errorf("appRoot(%q) = %q, want %q", in, got, want)
		}
	}
}

// Reads the real Info.plist of installed apps, when they are there.
func TestBundleOfInstalledApps(t *testing.T) {
	c := New().(*osController)
	for path, want := range map[string]string{
		"/Applications/Visual Studio Code.app/Contents/MacOS/Electron":  "com.microsoft.VSCode",
		"/Applications/Steam.app/Contents/MacOS/steam_osx":              "com.valvesoftware.steam",
		"/System/Applications/Calculator.app/Contents/MacOS/Calculator": "com.apple.calculator",
	} {
		if _, err := os.Stat(appRoot(path)); err != nil {
			continue
		}
		if got := c.bundleOf(path); got != want {
			t.Errorf("bundleOf(%q) = %q, want %q", path, got, want)
		}
	}
	if got := c.bundleOf("/Applications/ChatGPT.app/Contents/Resources/codex"); got != "" {
		t.Logf("ChatGPT.app on this Mac has bundle id %q", got)
	}
}
