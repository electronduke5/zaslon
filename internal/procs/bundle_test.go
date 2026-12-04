package procs

import (
	"testing"

	"github.com/electronduke5/zaslon/internal/config"
)

func classify(t *testing.T, p Proc, apps ...string) string {
	t.Helper()
	cfg := config.Default()
	cfg.Apps = apps
	ts := Targets(cfg)
	// Use the macOS rules regardless of the OS running the test.
	for i := range ts {
		if pr, ok := PresetByID(ts[i].ID); ok {
			ts[i].Rule = pr.Darwin
		}
	}
	got := Filter([]Proc{p}, ts, 0)
	if len(got) == 0 {
		return ""
	}
	return got[0].AppID
}

func TestCodexInChatGPTFolderIsCodex(t *testing.T) {
	codexApp := Proc{PID: 10, PPID: 1, Name: "ChatGPT", Path: "/Applications/ChatGPT.app/Contents/MacOS/ChatGPT", Bundle: "com.openai.codex"}
	if got := classify(t, codexApp, "chatgpt", "codex"); got != "codex" {
		t.Fatalf("Codex app in ChatGPT.app classified as %q", got)
	}
	if got := classify(t, codexApp, "chatgpt"); got != "" {
		t.Fatalf("ChatGPT rule caught the Codex app: %q", got)
	}
	bin := Proc{PID: 11, PPID: 1, Name: "codex", Path: "/Applications/ChatGPT.app/Contents/Resources/codex", Bundle: "com.openai.codex"}
	if got := classify(t, bin, "chatgpt", "codex"); got != "codex" {
		t.Fatalf("bundled codex binary classified as %q", got)
	}
}

func TestRealChatGPTIsChatGPT(t *testing.T) {
	chat := Proc{PID: 20, PPID: 1, Name: "ChatGPT", Path: "/Applications/ChatGPT.app/Contents/MacOS/ChatGPT", Bundle: "com.openai.chat"}
	if got := classify(t, chat, "codex", "chatgpt"); got != "chatgpt" {
		t.Fatalf("ChatGPT classified as %q", got)
	}
}

func TestCodexCLIWithoutBundle(t *testing.T) {
	cli := Proc{PID: 30, PPID: 1, Name: "codex", Path: "/opt/homebrew/bin/codex"}
	if got := classify(t, cli, "chatgpt", "codex"); got != "codex" {
		t.Fatalf("codex CLI classified as %q", got)
	}
}

func TestPathRuleStillWorksWithoutBundle(t *testing.T) {
	p := Proc{PID: 40, PPID: 1, Name: "ChatGPT", Path: "/Applications/ChatGPT.app/Contents/MacOS/ChatGPT"}
	if got := classify(t, p, "chatgpt"); got != "chatgpt" {
		t.Fatalf("no-bundle ChatGPT classified as %q", got)
	}
}

func TestVSCodeAndSteam(t *testing.T) {
	code := Proc{PID: 50, PPID: 1, Name: "Code Helper (Plugin)", Path: "/Applications/Visual Studio Code.app/Contents/Frameworks/Code Helper (Plugin).app/Contents/MacOS/Code Helper (Plugin)", Bundle: "com.microsoft.VSCode"}
	if got := classify(t, code, "vscode"); got != "vscode" {
		t.Fatalf("VS Code helper classified as %q", got)
	}
	steam := Proc{PID: 60, PPID: 1, Name: "steam_osx", Path: "/Applications/Steam.app/Contents/MacOS/steam_osx", Bundle: "com.valvesoftware.steam"}
	if got := classify(t, steam, "steam"); got != "steam" {
		t.Fatalf("Steam classified as %q", got)
	}
}

func TestOrca(t *testing.T) {
	app := Proc{PID: 20, PPID: 1, Name: "Orca Helper", Path: "/Applications/Orca.app/Contents/Frameworks/Orca Helper.app/Contents/MacOS/Orca Helper", Bundle: "com.stablyai.orca"}
	if got := classify(t, app, "orca"); got != "orca" {
		t.Fatalf("Orca helper classified as %q", got)
	}
	// An agent started in an Orca terminal belongs to Orca (child of the app).
	sh := Proc{PID: 21, PPID: 20, Name: "zsh", Path: "/bin/zsh"}
	cl := Proc{PID: 22, PPID: 21, Name: "claude", Path: "/Users/u/.local/bin/claude"}
	cfg := config.Default()
	cfg.Apps = []string{"orca"}
	ts := Targets(cfg)
	for i := range ts {
		if pr, ok := PresetByID(ts[i].ID); ok {
			ts[i].Rule = pr.Darwin
		}
	}
	if got := Filter([]Proc{app, sh, cl}, ts, 0); len(got) != 3 {
		t.Fatalf("Orca's terminal processes: %v", got)
	}
}

func TestChildrenFirst(t *testing.T) {
	ps := []Proc{{PID: 5, PPID: 1}, {PID: 9, PPID: 5}, {PID: 7, PPID: 9}, {PID: 3, PPID: 1}}
	got := ChildrenFirst(ps)
	pos := map[int]int{}
	for i, p := range got {
		pos[p.PID] = i
	}
	if !(pos[7] < pos[9] && pos[9] < pos[5]) {
		t.Fatalf("order %v", got)
	}
}
