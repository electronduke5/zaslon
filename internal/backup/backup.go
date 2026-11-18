// Package backup keeps a local, compressed copy of AI agents' chats (Claude
// Code, Codex, Claude desktop's Code tab and Cowork), so a chat deleted by the
// app itself (Claude Code drops chats older than 30 days by default) or by
// accident is still there.
//
// Each chat file becomes one gzip file under dst/<source>/<same path>.gz. Only
// files changed since the last run are copied. Nothing is ever deleted from the
// backup: a chat removed from the source keeps its copy, and a file that got
// shorter (rewritten rather than appended to) keeps its previous copy next to
// the new one.
package backup

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Source is one folder of chats. Keep decides which files (paths relative to
// Dir, with forward slashes) are chats worth keeping.
type Source struct {
	Name string
	Dir  string
	Keep func(rel string) bool
}

func ext(exts ...string) func(string) bool {
	return func(rel string) bool {
		for _, e := range exts {
			if strings.HasSuffix(rel, e) {
				return true
			}
		}
		return false
	}
}

// Sources lists the chat folders that exist on this computer.
func Sources(home string) []Source {
	desktop := filepath.Join(home, "Library", "Application Support", "Claude")
	switch runtime.GOOS {
	case "windows":
		desktop = filepath.Join(os.Getenv("APPDATA"), "Claude")
	case "linux":
		desktop = filepath.Join(home, ".config", "Claude")
	}
	all := []Source{
		{"claude-code", filepath.Join(home, ".claude", "projects"), ext(".jsonl")},
		{"codex", filepath.Join(home, ".codex", "sessions"), ext(".jsonl")},
		{"codex-archived", filepath.Join(home, ".codex", "archived_sessions"), ext(".jsonl")},
		// Titles and settings of the desktop app's Code tab sessions; their
		// transcripts are in ~/.claude/projects.
		{"claude-desktop-code", filepath.Join(desktop, "claude-code-sessions"), func(string) bool { return true }},
		// Cowork: transcripts (*.jsonl) and session descriptions (local_*.json).
		// Not the agent's working files (outputs/), not the skills cache.
		{"claude-cowork", filepath.Join(desktop, "local-agent-mode-sessions"), func(rel string) bool {
			if strings.HasPrefix(rel, "skills-plugin/") || strings.Contains(rel, "/outputs/") {
				return false
			}
			base := rel[strings.LastIndex(rel, "/")+1:]
			return strings.HasSuffix(rel, ".jsonl") || strings.HasPrefix(base, "local_") && strings.HasSuffix(base, ".json")
		}},
	}
	var out []Source
	for _, s := range all {
		if st, err := os.Stat(s.Dir); err == nil && st.IsDir() {
			out = append(out, s)
		}
	}
	return out
}

// Stats says what a run did.
type Stats struct {
	Files   int   // chat files seen
	Copied  int   // copied this run
	Failed  int   // could not be read or written
	Bytes   int64 // size of the copied originals
	Elapsed time.Duration
}

type entry struct {
	Size int64 `json:"size"`
	Mod  int64 `json:"mod"`
}

const manifestName = "manifest.json"

func readManifest(dst string) map[string]entry {
	m := map[string]entry{}
	if b, err := os.ReadFile(filepath.Join(dst, manifestName)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func writeManifest(dst string, m map[string]entry) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dst, manifestName+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dst, manifestName))
}

// Run copies changed chat files from srcs into dst.
func Run(ctx context.Context, dst string, srcs []Source) (Stats, error) {
	start := time.Now()
	var st Stats
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return st, err
	}
	m := readManifest(dst)
	dirty := false
	for _, s := range srcs {
		_ = filepath.WalkDir(s.Dir, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil || !d.Type().IsRegular() { // symlinks and the like are skipped
				return nil
			}
			rel, err := filepath.Rel(s.Dir, path)
			if err != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if !s.Keep(rel) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			st.Files++
			key := s.Name + "/" + rel
			cur := entry{info.Size(), info.ModTime().UnixNano()}
			out := filepath.Join(dst, s.Name, filepath.FromSlash(rel)) + ".gz"
			old, known := m[key]
			if known && old == cur {
				if _, err := os.Stat(out); err == nil {
					return nil
				}
			}
			if known && cur.Size < old.Size {
				// Rewritten, not appended to: keep what we had.
				stamp := time.Unix(0, old.Mod).Format("2006-01-02-150405")
				_ = os.Rename(out, strings.TrimSuffix(out, ".gz")+"."+stamp+".gz")
			}
			if err := copyGz(path, out, info.ModTime()); err != nil {
				st.Failed++
				return nil
			}
			m[key] = cur
			dirty = true
			st.Copied++
			st.Bytes += cur.Size
			return nil
		})
	}
	st.Elapsed = time.Since(start)
	if dirty {
		if err := writeManifest(dst, m); err != nil {
			return st, err
		}
	}
	return st, ctx.Err()
}

func copyGz(src, out string, mod time.Time) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(out), 0o700); err != nil {
		return err
	}
	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	zw, _ := gzip.NewWriterLevel(f, gzip.DefaultCompression)
	zw.Name = filepath.Base(src)
	zw.ModTime = mod
	_, err = io.Copy(zw, in)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Chtimes(tmp, mod, mod)
	return os.Rename(tmp, out)
}

// Size is how much space the backup takes.
func Size(dst string) int64 {
	var n int64
	_ = filepath.WalkDir(dst, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}
