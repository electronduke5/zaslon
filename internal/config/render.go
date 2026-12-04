package config

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// CommentLang picks the language of the comments in config.yaml ("ru" or "en").
// main sets it from the detected UI language before the first Save.
var CommentLang = "ru"

type tpl struct {
	rules, trusted, dns, profiles string
	header, apps, appsList, custom, allow, ips, countries, ping,
	freeze, offline, grace, closeT, keepFrozen, polite, route, tzc, backup, sites, interval, services, agree, ipv6, services6, menubar, theme, update, lang, notify string
}

var templates = map[string]tpl{
	"ru": {
		profiles: "# Профили правил: allow и app_rules под именем, переключаются в один клик.\n# Действуют правила выше; при переключении они сохраняются в активный профиль.",
		rules:    "# Свои правила для отдельных приложений вместо общих allow. Ключ - id из apps\n# или имя своего приложения. Пример:\n#   cursor:\n#     countries: [NL, DE, US]",
		trusted:  "# Доверенные сети: здесь приложения работают без проверки IP (дом, офис).\n# Сеть узнаётся по её роутеру. Проще добавлять из панели Zaslon: «Доверять этой сети».",
		dns:      "# Утечка DNS (запросы к сайтам идут мимо VPN): warn - предупредить,\n# block - заморозить, как при чужом IP, off - не проверять.",
		header: "# Zaslon - настройки. Сохраните файл, и Zaslon подхватит изменения сам, перезапуск не нужен.\n" +
			"# Справка: https://github.com/electronduke5/zaslon#настройки",
		apps: "# Какие приложения защищать. Готовые: claude, chatgpt, codex, cursor, windsurf,\n" +
			"# vscode, copilot, gemini, perplexity; работа: slack, zoom, figma, notion; фриланс: upwork;\n" +
			"# криптобиржи: binance, tradingview; музыка, видео, игры: spotify, steam;\n" +
			"# общение: telegram, discord, whatsapp.\n" +
			"# Браузеры (замирают целиком, со всеми вкладками): chrome, yandex, edge, brave, firefox.",
		appsList: "# Список и как их ищет Zaslon - в панели на странице «Приложения».",
		ping:     "# Счётчик пользователей Zaslon: on - раз в день отправлять номер версии и систему,\n# без IP и без номера установки; off - не отправлять; ask - спросить в окне Zaslon.",
		custom: "# Свои приложения. match - имя файла (myapp, myapp.exe) или часть пути (/MyApp.app/),\n" +
			"# для скриптов - часть командной строки с префиксом args: (args:my-cli.js).\n" +
			"# Пример:\n#   - name: My App\n#     match: [\"/MyApp.app/\", \"myapp.exe\"]",
		allow: "# Где приложениям можно работать. Подходит хоть что-то одно - значит можно.",
		ips:   "# IP или подсети: \"64.137.54.87\", \"64.137.54.0/24\"",
		countries: "# Коды стран: NL, DE, US. VPN часто меняет IP внутри страны -\n" +
			"# разрешите страну, и не придётся подтверждать каждый новый адрес.",
		freeze: "# Сменилась сеть (VPN, Wi-Fi) - заморозить приложения, пока не проверим IP.\n" +
			"# Обычно это доля секунды, и если IP прежний, приложение даже не заметит.",
		offline:    "# Пропал интернет - тоже заморозить.",
		grace:      "# Сколько держать приложения замороженными, ожидая разрешённый IP. Потом - закрыть.",
		closeT:     "# Сколько ждать, пока приложение закроется само, прежде чем завершить принудительно.",
		tzc:        "# Предупреждать, если часовой пояс компьютера не подходит к стране IP (warn или off).\n# Сайты видят пояс браузера: московское время при немецком IP выдаёт VPN.",
		route:      "# Спрашивать сами ИИ-сервисы (claude.ai, chatgpt.com, api.openai.com...), какой адрес они видят.\n# Ловит VPN, которые пускают эти домены мимо туннеля. Раз в 15 секунд и после смены сети.",
		sites:      "# Группы, чьи сайты расширение Zaslon тоже ставит на паузу: work, freelance,\n# crypto, media, chat. ИИ-сайты в расширении есть всегда.",
		backup:     "# Раз в час копировать чаты Claude Code, Codex и Claude desktop (Code, Cowork)\n# в папку chat-backup рядом с этим файлом, сжато. Удалённые чаты там остаются.",
		keepFrozen: "# Не закрывать программы: держать замороженными, пока не вернётся разрешённый IP.\n# Несохранённое не пропадёт, но и работать они не будут.",
		polite:     "# Закрывать вежливо: разморозить, чтобы программа сохранилась и вышла сама.\n# На это время у неё есть сеть с неразрешённым IP. По умолчанию закрывается прямо в заморозке.",
		interval:   "# Как часто сверять внешний IP, когда всё в порядке (не меньше 3s).",
		services:   "# Откуда узнавать внешний IP. Можно поставить свой сервер, отдающий IP текстом.",
		agree:      "# Сколько сервисов должны назвать один и тот же IP, чтобы ему поверить.\n# Если хоть один называет другой адрес - это похоже на утечку, приложения не разморозятся.",
		ipv6:       "# Проверять и внешний IPv6. Многие VPN заворачивают только IPv4, а по IPv6\n# программы продолжают ходить напрямую с вашим настоящим адресом.",
		services6:  "# Откуда узнавать внешний IPv6.",
		theme:      "# Оформление окна у часов и панели: system - как в системе, light - светлое, dark - тёмное.",
		menubar:    "# Что показывать в строке меню, через запятую: dot - цветная точка, flag - флаг страны,\n# ip - адрес. Например dot,flag - без IP (удобно на созвонах с показом экрана).",
		lang:       "# Язык: auto, ru, en.",
		notify:     "# Показывать уведомления.",
	},
	"en": {
		profiles: "# Rule profiles: allow and app_rules under a name, switched in one click.\n# The rules above are in force; switching stores them into the active profile.",
		rules:    "# Per-app rules instead of the shared allow list. The key is an id from apps\n# or a custom app's name. Example:\n#   cursor:\n#     countries: [NL, DE, US]",
		trusted:  "# Trusted networks: apps run here without the IP check (home, office).\n# A network is recognised by its router. Easier from the Zaslon panel: \"Trust this network\".",
		dns:      "# DNS leaks (lookups bypass the VPN): warn - notify, block - freeze like a\n# foreign IP, off - don't check.",
		header: "# Zaslon settings. Save the file and Zaslon picks the changes up, no restart needed.\n" +
			"# Docs: https://github.com/electronduke5/zaslon/blob/main/README.en.md#settings",
		apps: "# Which apps to protect. Built-in: claude, chatgpt, codex, cursor, windsurf,\n" +
			"# vscode, copilot, gemini, perplexity; work: slack, zoom, figma, notion; freelance: upwork;\n" +
			"# crypto: binance, tradingview; music, video, games: spotify, steam;\n" +
			"# chat: telegram, discord, whatsapp.\n" +
			"# Browsers (frozen whole, with every tab): chrome, yandex, edge, brave, firefox.",
		appsList: "# See the Apps page of the Zaslon panel for how each one is matched.",
		ping:     "# Zaslon's user count: on - once a day send the version and the OS, with no IP\n# and no install id; off - don't; ask - ask in the Zaslon window.",
		custom: "# Your own apps. match is a file name (myapp, myapp.exe) or part of a path (/MyApp.app/),\n" +
			"# for scripts - part of the command line prefixed with args: (args:my-cli.js).\n" +
			"# Example:\n#   - name: My App\n#     match: [\"/MyApp.app/\", \"myapp.exe\"]",
		allow: "# Where apps may run. Matching any one entry is enough.",
		ips:   "# IPs or subnets: \"64.137.54.87\", \"64.137.54.0/24\"",
		countries: "# Country codes: NL, DE, US. VPNs often rotate IPs within a country -\n" +
			"# allow the country so you don't have to confirm every new address.",
		freeze: "# Network changed (VPN, Wi-Fi) - freeze the apps until the IP is checked.\n" +
			"# Usually a fraction of a second; if the IP is the same, the app won't notice.",
		offline:    "# Internet is gone - freeze too.",
		grace:      "# How long to keep apps frozen waiting for an allowed IP before closing them.",
		closeT:     "# How long to wait for an app to quit on its own before force-closing it.",
		tzc:        "# Warn when the computer's time zone doesn't fit the IP's country (warn or off).\n# Sites see the browser's time zone: Moscow time with a German IP gives the VPN away.",
		route:      "# Ask the AI services themselves (claude.ai, chatgpt.com, api.openai.com...) which address they see.\n# Catches VPNs that send these domains around the tunnel. Every 15 seconds and after a network change.",
		sites:      "# Groups whose sites the Zaslon extension pauses too: work, freelance,\n# crypto, media, chat. AI sites are always in the extension.",
		backup:     "# Copy Claude Code, Codex and Claude desktop (Code, Cowork) chats hourly\n# into the chat-backup folder next to this file, compressed. Deleted chats stay there.",
		keepFrozen: "# Don't close the apps: keep them frozen until an allowed IP is back.\n# Nothing unsaved is lost, but they don't work either.",
		polite:     "# Close politely: un-freeze so the app can save and quit on its own.\n# Meanwhile it has network access with a disallowed IP. By default apps are closed while frozen.",
		interval:   "# How often to re-check the public IP while everything is fine (3s minimum).",
		services:   "# Where to get the public IP from. Any server that returns the IP as plain text works.",
		agree:      "# How many services must report the same IP to trust it.\n# If any one reports a different address it looks like a leak, and apps stay frozen.",
		ipv6:       "# Check the public IPv6 too. Many VPNs only tunnel IPv4, and apps keep\n# going out over IPv6 with your real address.",
		services6:  "# Where to get the public IPv6 from.",
		theme:      "# Look of the tray window and the panel: system - follow the OS, light, dark.",
		menubar:    "# What to show in the menu bar, comma-separated: dot - the colored dot, flag - the\n# country flag, ip - the address. E.g. dot,flag - no IP (handy when sharing your screen).",
		lang:       "# Language: auto, ru, en.",
		notify:     "# Show notifications.",
	},
}

func list(items []string) string {
	if len(items) == 0 {
		return " []"
	}
	var b strings.Builder
	for _, it := range items {
		b.WriteString("\n  - ")
		b.WriteString(strconv.Quote(it))
	}
	return b.String()
}

func indentList(items []string) string {
	if len(items) == 0 {
		return " []"
	}
	var b strings.Builder
	for _, it := range items {
		b.WriteString("\n    - ")
		b.WriteString(strconv.Quote(it))
	}
	return b.String()
}

func indent3(items []string) string {
	if len(items) == 0 {
		return " []"
	}
	var b strings.Builder
	for _, it := range items {
		b.WriteString("\n      - ")
		b.WriteString(strconv.Quote(it))
	}
	return b.String()
}

// Render writes the config as commented YAML.
func Render(c *Config) string {
	t, ok := templates[CommentLang]
	if !ok {
		t = templates["en"]
	}
	var custom strings.Builder
	if len(c.CustomApps) == 0 {
		custom.WriteString(" []")
	}
	for _, a := range c.CustomApps {
		fmt.Fprintf(&custom, "\n  - name: %s\n    match:", strconv.Quote(a.Name))
		custom.WriteString(indentList(a.Match))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", t.header)
	fmt.Fprintf(&b, "%s\n%s\napps:%s\n\n", t.apps, t.appsList, list(c.Apps))
	fmt.Fprintf(&b, "%s\ncustom_apps:%s\n\n", t.custom, custom.String())
	fmt.Fprintf(&b, "%s\nsite_groups:%s\n\n", t.sites, list(c.SiteGroups))
	fmt.Fprintf(&b, "%s\nallow:\n  %s\n  ips:%s\n  %s\n  countries:%s\n\n",
		t.allow, t.ips, indentList(c.Allow.IPs), strings.ReplaceAll(t.countries, "\n", "\n  "), indentList(c.Allow.Countries))
	fmt.Fprintf(&b, "%s\napp_rules:", t.rules)
	if len(c.AppRules) == 0 {
		b.WriteString(" {}")
	}
	keys := make([]string, 0, len(c.AppRules))
	for k := range c.AppRules {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		a := c.AppRules[k]
		fmt.Fprintf(&b, "\n  %s:\n    ips:%s\n    countries:%s", strconv.Quote(k), indent3(a.IPs), indent3(a.Countries))
	}
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\nactive_profile: %s\nprofiles:", t.profiles, strconv.Quote(c.ActiveProfile))
	if len(c.Profiles) == 0 {
		b.WriteString(" []")
	}
	for _, p := range c.Profiles {
		fmt.Fprintf(&b, "\n  - name: %s\n    allow:\n      ips:%s\n      countries:%s\n    app_rules:",
			strconv.Quote(p.Name), indentN(p.Allow.IPs, 4), indentN(p.Allow.Countries, 4))
		if len(p.AppRules) == 0 {
			b.WriteString(" {}")
		}
		keys := make([]string, 0, len(p.AppRules))
		for k := range p.AppRules {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			a := p.AppRules[k]
			fmt.Fprintf(&b, "\n      %s:\n        ips:%s\n        countries:%s", strconv.Quote(k), indentN(a.IPs, 5), indentN(a.Countries, 5))
		}
	}
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\ntrusted_networks:", t.trusted)
	if len(c.TrustedNetworks) == 0 {
		b.WriteString(" []")
	}
	for _, n := range c.TrustedNetworks {
		fmt.Fprintf(&b, "\n  - name: %s\n    id: %s", strconv.Quote(n.Name), strconv.Quote(n.ID))
	}
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s\nfreeze_on_network_change: %t\n\n", t.freeze, c.FreezeOnNetworkChange)
	fmt.Fprintf(&b, "%s\nblock_when_offline: %t\n\n", t.offline, c.BlockWhenOffline)
	fmt.Fprintf(&b, "%s\ngrace: %s\n\n", t.grace, c.Grace)
	fmt.Fprintf(&b, "%s\nclose_timeout: %s\n\n", t.closeT, c.CloseTimeout)
	fmt.Fprintf(&b, "%s\nkeep_frozen: %t\n\n", t.keepFrozen, c.KeepFrozen)
	fmt.Fprintf(&b, "%s\nclose_politely: %t\n\n", t.polite, c.ClosePolitely)
	fmt.Fprintf(&b, "%s\ncheck_interval: %s\n\n", t.interval, c.CheckInterval)
	fmt.Fprintf(&b, "%s\nip_services:%s\n\n", t.services, list(c.IPServices))
	fmt.Fprintf(&b, "%s\nmin_agree: %d\n\n", t.agree, c.MinAgree)
	fmt.Fprintf(&b, "%s\ncheck_ipv6: %t\n\n", t.ipv6, c.CheckIPv6)
	fmt.Fprintf(&b, "%s\nroute_check: %t\n\n", t.route, c.RouteCheck)
	fmt.Fprintf(&b, "%s\ntimezone_check: %s\n\n", t.tzc, c.TimezoneCheck)
	fmt.Fprintf(&b, "%s\ndns_check: %s\n\n", t.dns, c.DNSCheck)
	fmt.Fprintf(&b, "%s\nchat_backup: %t\n\n", t.backup, c.ChatBackup)
	fmt.Fprintf(&b, "%s\nipv6_services:%s\n\n", t.services6, list(c.IPv6Services))
	fmt.Fprintf(&b, "%s\nmenubar: %s\n\n", t.menubar, c.MenuBar)
	fmt.Fprintf(&b, "%s\ntheme: %s\n\n", t.theme, c.Theme)
	fmt.Fprintf(&b, "%s\nupdate_check: %t\n\n", t.update, c.UpdateCheck)
	fmt.Fprintf(&b, "%s\nusage_ping: %s\n\n", t.ping, c.UsagePing)
	fmt.Fprintf(&b, "%s\nlanguage: %s\n\n", t.lang, c.Language)
	fmt.Fprintf(&b, "%s\nnotifications: %t\n", t.notify, c.Notifications)
	return b.String()
}

// indentN renders a list nested n levels (two spaces each) deep.
func indentN(xs []string, n int) string {
	if len(xs) == 0 {
		return " []"
	}
	pad := strings.Repeat("  ", n)
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, "\n%s- %s", pad, strconv.Quote(x))
	}
	return b.String()
}
