package backup

import (
	"compress/gzip"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, s string, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func readGz(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestIncrementalAndKeepsDeleted(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	srcs := []Source{{"cc", src, ext(".jsonl")}}
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	write(t, filepath.Join(src, "p1", "a.jsonl"), "one\n", t0)
	write(t, filepath.Join(src, "p1", "skip.txt"), "x", t0)
	write(t, filepath.Join(src, "b.jsonl"), "bee\n", t0)

	st, err := Run(context.Background(), dst, srcs)
	if err != nil || st.Copied != 2 || st.Files != 2 {
		t.Fatalf("first run: %+v %v", st, err)
	}
	if got := readGz(t, filepath.Join(dst, "cc", "p1", "a.jsonl.gz")); got != "one\n" {
		t.Fatalf("copy = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dst, "cc", "p1", "skip.txt.gz")); err == nil {
		t.Fatal("non-chat file copied")
	}

	st, _ = Run(context.Background(), dst, srcs)
	if st.Copied != 0 {
		t.Fatalf("unchanged files copied again: %+v", st)
	}

	write(t, filepath.Join(src, "p1", "a.jsonl"), "one\ntwo\n", t0.Add(time.Minute))
	os.Remove(filepath.Join(src, "b.jsonl"))
	st, _ = Run(context.Background(), dst, srcs)
	if st.Copied != 1 {
		t.Fatalf("appended file not copied once: %+v", st)
	}
	if got := readGz(t, filepath.Join(dst, "cc", "p1", "a.jsonl.gz")); got != "one\ntwo\n" {
		t.Fatalf("updated copy = %q", got)
	}
	if got := readGz(t, filepath.Join(dst, "cc", "b.jsonl.gz")); got != "bee\n" {
		t.Fatal("deleted chat's copy is gone")
	}
}

func TestShrunkFileKeepsOldCopy(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	srcs := []Source{{"cc", src, ext(".jsonl")}}
	t0 := time.Now().Add(-time.Hour).Truncate(time.Second)
	p := filepath.Join(src, "a.jsonl")
	write(t, p, "long history\n", t0)
	Run(context.Background(), dst, srcs)
	write(t, p, "short\n", t0.Add(time.Minute))
	Run(context.Background(), dst, srcs)

	if got := readGz(t, filepath.Join(dst, "cc", "a.jsonl.gz")); got != "short\n" {
		t.Fatalf("current copy = %q", got)
	}
	ents, _ := os.ReadDir(filepath.Join(dst, "cc"))
	found := false
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "a.jsonl.") && e.Name() != "a.jsonl.gz" {
			found = readGz(t, filepath.Join(dst, "cc", e.Name())) == "long history\n"
		}
	}
	if !found {
		t.Fatal("previous longer copy not kept")
	}
}

func TestMissingCopyIsRestored(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	srcs := []Source{{"cc", src, ext(".jsonl")}}
	write(t, filepath.Join(src, "a.jsonl"), "x\n", time.Now().Add(-time.Hour))
	Run(context.Background(), dst, srcs)
	os.Remove(filepath.Join(dst, "cc", "a.jsonl.gz"))
	st, _ := Run(context.Background(), dst, srcs)
	if st.Copied != 1 {
		t.Fatalf("copy deleted from backup not made again: %+v", st)
	}
}

func TestCoworkFilter(t *testing.T) {
	home := t.TempDir()
	cw := filepath.Join(home, "Library", "Application Support", "Claude", "local-agent-mode-sessions")
	if err := os.MkdirAll(cw, 0o755); err != nil {
		t.Fatal(err)
	}
	var keep func(string) bool
	for _, s := range Sources(home) {
		if s.Name == "claude-cowork" {
			keep = s.Keep
		}
	}
	if keep == nil {
		t.Skip("desktop folder differs on this OS")
	}
	cases := map[string]bool{
		"a/b/local_1/audit.jsonl":                         true,
		"a/b/local_1/.claude/projects/x/s.jsonl":          true,
		"a/b/local_1.json":                                true,
		"a/b/local_1/.audit-key":                          false,
		"a/b/local_1/outputs/report.docx":                 false,
		"a/b/local_1/outputs/node_modules/p/package.json": false,
		"a/b/local_1/outputs/log.jsonl":                   false,
		"skills-plugin/x/y.jsonl":                         false,
		"a/cowork-gb-cache.json":                          false,
	}
	for rel, want := range cases {
		if keep(rel) != want {
			t.Errorf("keep(%q) = %v, want %v", rel, !want, want)
		}
	}
}
