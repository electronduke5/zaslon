package procs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledDarwin(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "Applications", "Figma.app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".local", "bin", "gemini"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	figma, _ := PresetByID("figma")
	gemini, _ := PresetByID("gemini")
	upwork, _ := PresetByID("upwork")
	if !Installed(figma, home) || !Installed(gemini, home) {
		t.Fatal("app in ~/Applications or tool in ~/.local/bin not seen")
	}
	if exists("/Applications/Upwork.app") {
		t.Skip("Upwork really is installed here")
	}
	if Installed(upwork, home) {
		t.Fatal("Upwork reported installed")
	}
}
