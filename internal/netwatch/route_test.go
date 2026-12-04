package netwatch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTrace(t *testing.T) {
	r, ok := parseTrace(strings.NewReader("fl=1\nh=claude.ai\nip=64.137.54.87\nts=1\nloc=NL\ncolo=AMS\n"))
	if !ok || r.IP != "64.137.54.87" || r.Country != "NL" {
		t.Fatalf("got %+v %v", r, ok)
	}
	r, ok = parseTrace(strings.NewReader("ip=2a01:4f8::1\nloc=XX\n"))
	if !ok || r.Country != "" {
		t.Fatalf("unknown country not dropped: %+v", r)
	}
	if _, ok := parseTrace(strings.NewReader("<html>blocked</html>")); ok {
		t.Fatal("parsed a page that isn't a trace")
	}
}

func TestClaudeCodeProxy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // the home folder on Windows
	if ClaudeCodeProxy() != nil {
		t.Fatal("proxy without settings.json")
	}
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(`{"env":{"HTTPS_PROXY":"127.0.0.1:7890"}}`), 0o644)
	u := ClaudeCodeProxy()
	if u == nil || u.String() != "http://127.0.0.1:7890" {
		t.Fatalf("got %v", u)
	}
}
