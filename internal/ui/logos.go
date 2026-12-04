package ui

// logo is a brand logo for a preset (panel/logos/<file>.svg, Simple Icons,
// CC0) on its brand colour, shown when the app's own icon isn't found.
type logo struct {
	File string `json:"file"`
	Bg   string `json:"bg"`
}

var logos = map[string]logo{
	"claude":      {"claude", "#D97757"},
	"chatgpt":     {"openai", "#10A37F"},
	"codex":       {"openai", "#111111"},
	"cursor":      {"cursor", "#111111"},
	"vscode":      {"visualstudiocode", "#007ACC"},
	"windsurf":    {"windsurf", "#0B100F"},
	"copilot":     {"githubcopilot", "#111111"},
	"gemini":      {"googlegemini", "#8E75B2"},
	"perplexity":  {"perplexity", "#1FB8CD"},
	"telegram":    {"telegram", "#26A5E4"},
	"discord":     {"discord", "#5865F2"},
	"slack":       {"slack", "#4A154B"},
	"steam":       {"steam", "#111111"},
	"zoom":        {"zoom", "#0B5CFF"},
	"whatsapp":    {"whatsapp", "#25D366"},
	"figma":       {"figma", "#F24E1E"},
	"notion":      {"notion", "#111111"},
	"upwork":      {"upwork", "#14A800"},
	"binance":     {"binance", "#F0B90B"},
	"tradingview": {"tradingview", "#131622"},
	"spotify":     {"spotify", "#1ED760"},
	"chrome":      {"googlechrome", "#4285F4"},
	"edge":        {"microsoftedge", "#0078D7"},
	"brave":       {"brave", "#FB542B"},
	"firefox":     {"firefoxbrowser", "#FF7139"},
}
