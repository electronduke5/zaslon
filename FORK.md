# Zaslon

Zaslon is a fork of [Kordon](https://github.com/ef1m03/kordon) 1.2.2 by Efimov Dev,
taken from commit `e01c7c43`, the last one published under GPL-3.0. Zaslon is
distributed under the same GPL-3.0 license (see LICENSE). "Kordon" and its logo
belong to Efimov Dev and are not used for this product.

## Changes from Kordon (2026-11-18)

- Renamed to Zaslon: menu, panel, tray window, notifications, CLI (`zaslon`),
  bundle id `dev.local.zaslon`, LaunchAgent label, Windows autostart value.
- Separate data folder (`~/Library/Application Support/Zaslon`, `%APPDATA%\Zaslon`,
  `~/.config/zaslon`), log `zaslon.log`, lock `zaslon.lock`, env `ZASLON_DIR`, so it
  can live next to an installed Kordon.
- Browser extension port moved from 47833 to 47834 (extension updated to match).
- Updates come from the fork's own releases (`internal/update.Repo` =
  `electronduke5/zaslon`), never from `ef1m03/kordon` (those are closed-source).
  Go module `github.com/electronduke5/zaslon`, command in `cmd/zaslon`.
- No calls to the Efimov Dev service (user count, Telegram alerts). They turn on
  only if `ZASLON_CLOUD_URL` points to your own deployment of `server/kordon_cloud.py`;
  otherwise the panel hides those settings.
- "Report a problem" opens the local log instead of an issue in the upstream repo.
- Studio and support links removed; "About" links to the upstream GPL source.
- New app icon (a barrier gate) instead of the Kordon shield.

## Build (macOS)

```bash
VERSION=1.3.0 bash scripts/build-mac.sh   # dist/Zaslon.app, dist/Zaslon-macos.zip, dist/Zaslon-macos.dmg
```

## Added in Zaslon (re-implemented from Kordon's public changelog, no closed code used)

- Helper processes are reaped: no zombies piling up on macOS.
- If Zaslon crashes, the supervisor freezes the protected apps at once; the
  restarted process releases them after the IP check (`crash-frozen.json`).
- Apps are frozen before the computer sleeps and released only after a check
  made on wake (IOKit on macOS, logind on Linux, clock jump everywhere).
- A failed IP check is retried once before "offline" (slow DNS).
- Terminal agents are frozen without their shell noticing (no "suspended",
  no background job, no mouse escape codes in the prompt).
- By default apps are never closed (`keep_frozen: true`): they wait frozen for an
  allowed IP. With `keep_frozen: false` they are closed while still frozen;
  `close_politely: true` restores the old  SIGTERM + resume. "Close the apps now" closes them at once.
- Route check: claude.ai, api.anthropic.com, chatgpt.com, api.openai.com and
  www.perplexity.ai are asked which address they see (`route_check`).
- Split routing: AI apps are judged by what their own services see, so a VPN
  that sends some IP services another way doesn't freeze them. Claude Code's
  proxy from `~/.claude/settings.json` is checked too.
- The DNS cache is flushed on a network change and again 3 s later.
- Time zone check: warns once when the system time zone doesn't fit the
  country sites see (`timezone_check: warn|off`); macOS and Linux.
- Rule profiles ("Work: NL only", "Personal: NL, DE, FI"): allow + app_rules
  under a name, switched in the tray window, the panel or `zaslon profile NAME`.
- Reconnect fixes: answers to checks started on the previous network or
  before a sleep are ignored (they could release the apps unchecked); a new
  check starts at once on a network change; a lost wake event no longer
  leaves protection deaf to every check.
- macOS apps are told apart by bundle id: the Codex app (com.openai.codex)
  is Codex even in a folder named ChatGPT.app. New presets: Visual Studio
  Code (with its terminals and extensions), Steam.
- `zaslon run [--allow NL,DE] [--close] -- CMD`: guards one command and what
  it starts. It begins frozen and runs only after the IP check; with a
  disallowed IP it freezes, and continues when the VPN is back. Exit code is
  the command's. Uses config.yaml read-only.
- Chat backup (`chat_backup: true`): every hour the changed chats of Claude Code
  (`~/.claude/projects`), Codex (`~/.codex/sessions`, `archived_sessions`) and
  Claude desktop (Code tab session list, Cowork transcripts) are copied,
  gzipped, into `chat-backup/` in the data folder. Chats deleted at the source
  keep their copy; a file that shrank keeps its previous copy too. Local only;
  chats of the Chat tab and of the websites live on the servers and are not
  covered. `zaslon backup` runs it now, `zaslon backup dir` prints the folder.
- App groups by task: AI, Work (Slack, Zoom, Figma, Notion), Freelance (Upwork),
  Crypto and trading (Binance, TradingView), Music, video and games (Spotify,
  Steam), Chat (Telegram, Discord, WhatsApp). "Protect all" turns on a group's
  apps and its sites in the browser extension (`site_groups`): Upwork, Fiverr,
  Binance, Bybit, OKX, Figma, Notion, Netflix and others. Extension 1.1 takes
  those sites from Zaslon and blocks them at the network level.
- Orca preset (com.stablyai.orca), with everything started in its terminals.
- Frozen processes are resumed children first, so a terminal's shell never
  sees its agent stopped (matters when the shell itself is protected, as in
  Orca or VS Code terminals).
- The tray window shrinks back to its content (it could only grow before).
- Live test of typing into a terminal agent after unfreeze (raw mode, mouse
  reporting, keys typed while frozen; `ZASLON_JOB_TEST=1`). It also shows the
  failure children-first resuming prevents: a shell resumed before its agent
  reports "suspended" and keys stop reaching the agent. Every resume path now
  goes children first (rule changes and unprotecting while frozen too).
- Short app list: the Apps page shows protected, running, installed (macOS:
  by bundle id or .app in Applications; command-line tools in the usual bin
  folders) and once-seen apps (`seen-apps.json`); the rest are under
  "Show all apps".
- Menu bar parts switch on and off one by one: colored dot, flag, IP
  (`menubar: dot,flag,ip`; old ip/country/icon values are converted). In the
  tray menu, the panel's settings and config.yaml.
- Light and dark theme (`theme: system|light|dark`, in the panel's settings):
  the panel and the tray window follow it, on macOS the tray window's blur too.
- Tray window redesign: a shield signal with the state inside (check, pause,
  cross, slash). When closing is pending a ring around it counts the
  seconds down; when apps stay paused with no deadline it shows how long they
  have been paused. Protected apps are rows with their state on the right.
- Real app icons on macOS: the panel and the tray window draw each app's icon
  from its .app on this computer (`/api/icon/<id>`, rendered by AppKit, never
  bundled); apps not found show a Simple Icons logo (CC0) on the brand colour,
  or the letter when there is none.
