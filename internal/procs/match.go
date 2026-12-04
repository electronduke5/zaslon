// Package procs finds the protected apps' processes and freezes, resumes and closes them.
package procs

import (
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/electronduke5/zaslon/internal/config"
)

// Proc is one running process.
type Proc struct {
	PID   int
	PPID  int
	Start int64  // start time in OS units, 0 if unknown; actions skip a reused PID whose start differs
	Name  string // executable file name: "Claude", "claude.exe"
	Path  string // full executable path, may be empty if the OS hides it
	Args  string // command line, only collected for interpreters (node, python...)
	// Bundle is the macOS bundle id of the app the executable lives in (the
	// outermost .app), "" elsewhere or outside an app.
	Bundle string
	App    string // which protected app it belongs to (display name)
	AppID  string // its preset id or lowercased custom name
}

// Rule matches processes of one app. See config template for the syntax.
type Rule struct {
	Names []string // exact executable name, case-insensitive, ".exe" optional
	Paths []string // substring of the executable path
	Args  []string // substring of the command line
	// Bundles: macOS bundle ids (exact, or a prefix ending in "."). When a rule
	// has them and the process is inside an app, the bundle decides and Paths
	// are not consulted: the Codex app may well sit in a folder named ChatGPT.app.
	Bundles []string
}

type Preset struct {
	ID, Name string
	Cat      string // category ID (see Categories); "" for browsers
	Browser  bool   // frozen whole, with every tab; listed separately
	Darwin   Rule
	Windows  Rule
	Linux    Rule
}

func (p Preset) Rule() Rule {
	switch runtime.GOOS {
	case "darwin":
		return p.Darwin
	case "windows":
		return p.Windows
	default:
		return p.Linux
	}
}

// Category is a set of presets by task. Sites are what the browser extension
// pauses for it when the category's sites are on (AI sites are built into the
// extension itself).
type Category struct {
	ID    string
	Sites []string
}

// Categories in the order the panel shows them. Services in the non-AI ones
// are known to lock accounts seen from a disallowed country.
var Categories = []Category{
	{ID: "ai"},
	{ID: "work", Sites: []string{"figma.com", "notion.so", "notion.com", "slack.com", "miro.com", "linear.app", "zoom.us"}},
	{ID: "freelance", Sites: []string{"upwork.com", "fiverr.com", "freelancer.com", "toptal.com", "contra.com"}},
	{ID: "crypto", Sites: []string{"binance.com", "bybit.com", "okx.com", "tradingview.com", "coinbase.com", "kraken.com", "kucoin.com"}},
	{ID: "media", Sites: []string{"netflix.com", "spotify.com", "disneyplus.com", "max.com", "primevideo.com", "store.steampowered.com", "steamcommunity.com"}},
	{ID: "chat", Sites: []string{"discord.com", "web.whatsapp.com"}},
}

// CategorySites lists the sites of the given categories, without repeats.
func CategorySites(ids []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range Categories {
		if !slices.Contains(ids, c.ID) {
			continue
		}
		for _, s := range c.Sites {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// Presets are the apps people most often keep behind a VPN.
var Presets = []Preset{
	{ID: "claude", Name: "Claude", Cat: "ai",
		Darwin:  Rule{Paths: []string{"/Claude.app/"}, Names: []string{"claude"}, Args: []string{"@anthropic-ai/claude-code"}},
		Windows: Rule{Names: []string{"claude"}, Paths: []string{`\AnthropicClaude\`}},
		Linux:   Rule{Names: []string{"claude"}, Args: []string{"@anthropic-ai/claude-code"}}},
	{ID: "chatgpt", Name: "ChatGPT", Cat: "ai",
		Darwin:  Rule{Bundles: []string{"com.openai.chat"}, Paths: []string{"/ChatGPT.app/"}},
		Windows: Rule{Names: []string{"ChatGPT"}},
		Linux:   Rule{Names: []string{"chatgpt"}}},
	{ID: "codex", Name: "Codex", Cat: "ai",
		Darwin:  Rule{Bundles: []string{"com.openai.codex"}, Paths: []string{"/Codex.app/"}, Names: []string{"codex"}, Args: []string{"@openai/codex"}},
		Windows: Rule{Names: []string{"codex"}},
		Linux:   Rule{Names: []string{"codex"}, Args: []string{"@openai/codex"}}},
	{ID: "cursor", Name: "Cursor", Cat: "ai",
		Darwin:  Rule{Paths: []string{"/Cursor.app/"}},
		Windows: Rule{Names: []string{"Cursor"}},
		Linux:   Rule{Names: []string{"cursor"}}},
	{ID: "vscode", Name: "Visual Studio Code", Cat: "ai",
		Darwin:  Rule{Bundles: []string{"com.microsoft.VSCode", "com.microsoft.VSCodeInsiders"}, Paths: []string{"/Visual Studio Code.app/"}},
		Windows: Rule{Names: []string{"Code", "Code - Insiders"}},
		Linux:   Rule{Names: []string{"code", "code-insiders"}, Paths: []string{"/usr/share/code/"}}},
	{ID: "windsurf", Name: "Windsurf", Cat: "ai",
		Darwin:  Rule{Paths: []string{"/Windsurf.app/"}},
		Windows: Rule{Names: []string{"Windsurf"}},
		Linux:   Rule{Names: []string{"windsurf"}}},
	{ID: "copilot", Name: "GitHub Copilot", Cat: "ai",
		Darwin:  Rule{Names: []string{"copilot"}, Args: []string{"@github/copilot"}},
		Windows: Rule{Names: []string{"copilot"}},
		Linux:   Rule{Names: []string{"copilot"}, Args: []string{"@github/copilot"}}},
	{ID: "gemini", Name: "Gemini CLI", Cat: "ai",
		Darwin:  Rule{Names: []string{"gemini"}, Args: []string{"@google/gemini-cli"}},
		Windows: Rule{Names: []string{"gemini"}},
		Linux:   Rule{Names: []string{"gemini"}, Args: []string{"@google/gemini-cli"}}},
	// Orca runs coding agents in its own terminals; the agents themselves
	// (claude, codex) are matched by their own presets.
	{ID: "orca", Name: "Orca", Cat: "ai",
		Darwin:  Rule{Bundles: []string{"com.stablyai.orca"}, Paths: []string{"/Orca.app/"}},
		Windows: Rule{Names: []string{"Orca"}},
		Linux:   Rule{Paths: []string{"/opt/Orca/"}}}, // not by name: "orca" is also GNOME's screen reader
	{ID: "perplexity", Name: "Perplexity", Cat: "ai",
		Darwin:  Rule{Paths: []string{"/Perplexity.app/"}},
		Windows: Rule{Names: []string{"Perplexity"}},
		Linux:   Rule{Names: []string{"perplexity"}}},
	{ID: "telegram", Name: "Telegram", Cat: "chat",
		Darwin:  Rule{Paths: []string{"/Telegram.app/", "/Telegram Desktop.app/"}},
		Windows: Rule{Names: []string{"Telegram"}},
		Linux:   Rule{Names: []string{"telegram-desktop", "Telegram"}}},
	{ID: "discord", Name: "Discord", Cat: "chat",
		Darwin:  Rule{Paths: []string{"/Discord.app/"}},
		Windows: Rule{Names: []string{"Discord"}},
		Linux:   Rule{Names: []string{"Discord", "discord"}}},
	{ID: "slack", Name: "Slack", Cat: "work",
		Darwin:  Rule{Paths: []string{"/Slack.app/"}},
		Windows: Rule{Names: []string{"slack"}},
		Linux:   Rule{Names: []string{"slack"}}},
	{ID: "steam", Name: "Steam", Cat: "media",
		Darwin:  Rule{Bundles: []string{"com.valvesoftware.steam"}, Paths: []string{"/Steam.app/"}},
		Windows: Rule{Names: []string{"steam", "steamwebhelper"}},
		Linux:   Rule{Names: []string{"steam", "steamwebhelper"}}},
	{ID: "zoom", Name: "Zoom", Cat: "work",
		Darwin:  Rule{Paths: []string{"/zoom.us.app/"}},
		Windows: Rule{Names: []string{"Zoom"}},
		Linux:   Rule{Names: []string{"zoom"}}},

	{ID: "whatsapp", Name: "WhatsApp", Cat: "chat",
		Darwin:  Rule{Paths: []string{"/WhatsApp.app/"}},
		Windows: Rule{Names: []string{"WhatsApp"}},
		Linux:   Rule{Names: []string{"whatsapp"}}},
	{ID: "figma", Name: "Figma", Cat: "work",
		Darwin:  Rule{Paths: []string{"/Figma.app/"}},
		Windows: Rule{Names: []string{"Figma", "figma_agent"}},
		Linux:   Rule{Names: []string{"figma-linux"}}},
	{ID: "notion", Name: "Notion", Cat: "work",
		Darwin:  Rule{Paths: []string{"/Notion.app/"}},
		Windows: Rule{Names: []string{"Notion"}},
		Linux:   Rule{Names: []string{"notion", "notion-app"}}},
	{ID: "upwork", Name: "Upwork", Cat: "freelance",
		Darwin:  Rule{Paths: []string{"/Upwork.app/"}},
		Windows: Rule{Names: []string{"Upwork"}},
		Linux:   Rule{Names: []string{"upwork"}}},
	{ID: "binance", Name: "Binance", Cat: "crypto",
		Darwin:  Rule{Paths: []string{"/Binance.app/"}},
		Windows: Rule{Names: []string{"Binance"}},
		Linux:   Rule{Names: []string{"binance"}}},
	{ID: "tradingview", Name: "TradingView", Cat: "crypto",
		Darwin:  Rule{Paths: []string{"/TradingView.app/"}},
		Windows: Rule{Names: []string{"TradingView"}},
		Linux:   Rule{Names: []string{"tradingview"}}},
	{ID: "spotify", Name: "Spotify", Cat: "media",
		Darwin:  Rule{Paths: []string{"/Spotify.app/"}},
		Windows: Rule{Names: []string{"Spotify"}},
		Linux:   Rule{Names: []string{"spotify"}}},

	// Browsers, for AI used on the web. Safari isn't here: its tabs run in
	// WebKit system processes that also serve Mail and other apps.
	{ID: "chrome", Name: "Google Chrome", Browser: true,
		Darwin:  Rule{Paths: []string{"/Google Chrome.app/"}},
		Windows: Rule{Names: []string{"chrome"}},
		Linux:   Rule{Names: []string{"chrome"}}},
	{ID: "yandex", Name: "Яндекс Браузер", Browser: true,
		Darwin:  Rule{Paths: []string{"/Yandex.app/"}},
		Windows: Rule{Paths: []string{`\Yandex\YandexBrowser\`}},
		Linux:   Rule{Paths: []string{"/opt/yandex/browser"}}},
	{ID: "edge", Name: "Microsoft Edge", Browser: true,
		Darwin:  Rule{Paths: []string{"/Microsoft Edge.app/"}},
		Windows: Rule{Names: []string{"msedge"}},
		Linux:   Rule{Names: []string{"msedge"}}},
	{ID: "brave", Name: "Brave", Browser: true,
		Darwin:  Rule{Paths: []string{"/Brave Browser.app/"}},
		Windows: Rule{Names: []string{"brave"}},
		Linux:   Rule{Names: []string{"brave"}}},
	{ID: "firefox", Name: "Firefox", Browser: true,
		Darwin:  Rule{Paths: []string{"/Firefox.app/"}},
		Windows: Rule{Names: []string{"firefox"}},
		Linux:   Rule{Names: []string{"firefox", "firefox-bin"}}},
}

func PresetByID(id string) (Preset, bool) {
	for _, p := range Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// ParseMatch turns the config syntax ("name", "/path/part/", "args:x") into a Rule.
func ParseMatch(items []string) Rule {
	var r Rule
	for _, s := range items {
		s = strings.TrimSpace(s)
		switch {
		case s == "":
		case strings.HasPrefix(s, "args:"):
			r.Args = append(r.Args, strings.TrimPrefix(s, "args:"))
		case strings.ContainsAny(s, `/\`):
			r.Paths = append(r.Paths, s)
		default:
			r.Names = append(r.Names, s)
		}
	}
	return r
}

// NeedsArgs reports whether a rule can only match by command line.
func (r Rule) NeedsArgs() bool { return len(r.Args) > 0 }

func trimExe(s string) string { return strings.TrimSuffix(strings.ToLower(s), ".exe") }

func (r Rule) Match(p Proc) bool {
	name := trimExe(p.Name)
	for _, n := range r.Names {
		if name == trimExe(n) {
			return true
		}
	}
	pathsCount := true
	if len(r.Bundles) > 0 && p.Bundle != "" {
		for _, b := range r.Bundles {
			if strings.EqualFold(p.Bundle, b) || (strings.HasSuffix(b, ".") && strings.HasPrefix(strings.ToLower(p.Bundle), strings.ToLower(b))) {
				return true
			}
		}
		pathsCount = false
	}
	path := strings.ToLower(p.Path)
	for _, s := range r.Paths {
		if pathsCount && path != "" && strings.Contains(path, strings.ToLower(s)) {
			return true
		}
	}
	args := strings.ToLower(p.Args)
	for _, s := range r.Args {
		if args != "" && strings.Contains(args, strings.ToLower(s)) {
			return true
		}
	}
	return false
}

// Target is a named rule to look for.
type Target struct {
	ID   string // preset id, or a custom app's lowercased name (the key in app_rules)
	Name string
	Rule Rule
}

// Targets builds the list of apps to protect from the config.
func Targets(c *config.Config) []Target {
	var ts []Target
	for _, id := range c.Apps {
		if p, ok := PresetByID(id); ok {
			ts = append(ts, Target{ID: p.ID, Name: p.Name, Rule: p.Rule()})
		}
	}
	for _, a := range c.CustomApps {
		ts = append(ts, Target{ID: strings.ToLower(a.Name), Name: a.Name, Rule: ParseMatch(a.Match)})
	}
	return ts
}

// Filter keeps the processes that belong to one of the targets and labels them.
// Children count too, whatever their name: Claude Code runs MCP servers, curl,
// git and shells, and those reach the network just as well as the app itself.
func Filter(all []Proc, ts []Target, self int) []Proc {
	children := map[int][]int{}
	byPID := make(map[int]Proc, len(all))
	for _, p := range all {
		byPID[p.PID] = p
		if p.PPID != p.PID {
			children[p.PPID] = append(children[p.PPID], p.PID)
		}
	}
	// Zaslon's own children (the panel window: Edge on Windows) are never
	// frozen, even when the same app is protected.
	mine := map[int]bool{}
	if self > 1 {
		for q := []int{self}; len(q) > 0; q = q[1:] {
			if !mine[q[0]] {
				mine[q[0]] = true
				q = append(q, children[q[0]]...)
			}
		}
	}
	app := map[int]Target{}
	var queue []int
	for _, p := range all {
		if mine[p.PID] || p.PID <= 1 {
			continue
		}
		for _, t := range ts {
			if t.Rule.Match(p) {
				app[p.PID] = t
				queue = append(queue, p.PID)
				break
			}
		}
	}
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		for _, c := range children[pid] {
			if _, seen := app[c]; seen || mine[c] || c <= 1 {
				continue
			}
			app[c] = app[pid]
			queue = append(queue, c)
		}
	}
	out := make([]Proc, 0, len(app))
	for pid, t := range app {
		p := byPID[pid]
		p.App, p.AppID = t.Name, t.ID
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// AppNames lists distinct app names in processes, for messages like "Заморожено: Claude, Cursor".
func AppNames(ps []Proc) []string {
	seen := map[string]bool{}
	var names []string
	for _, p := range ps {
		if !seen[p.App] {
			seen[p.App] = true
			names = append(names, p.App)
		}
	}
	sort.Strings(names)
	return names
}

// isInterpreter: command lines are expensive to read, so only these get them.
func isInterpreter(name string) bool {
	switch trimExe(filepath.Base(name)) {
	case "node", "python", "python3", "bun", "deno":
		return true
	}
	return false
}

// Controller is the OS-specific part.
type Controller interface {
	List() ([]Proc, error)
	Freeze(p Proc) error
	Resume(p Proc) error
	Close(p Proc) error // ask to quit (SIGTERM / WM_CLOSE); a frozen process is resumed first
	Kill(p Proc) error
}

// ChildrenFirst orders processes so that every one comes before its parent
// (within the list). Resuming in this order lets a terminal's agent run again
// before the shell above it, so the shell never sees a stopped job: it would
// print "suspended" and take the terminal away from the agent.
func ChildrenFirst(ps []Proc) []Proc {
	in := make(map[int]Proc, len(ps))
	for _, p := range ps {
		in[p.PID] = p
	}
	depth := func(p Proc) int {
		d := 0
		for q, ok := p, true; ok && d < 64; d++ {
			if q.PPID == q.PID {
				break
			}
			q, ok = in[q.PPID]
		}
		return d
	}
	out := append([]Proc(nil), ps...)
	sort.SliceStable(out, func(i, j int) bool {
		di, dj := depth(out[i]), depth(out[j])
		if di != dj {
			return di > dj
		}
		return out[i].PID > out[j].PID
	})
	return out
}
