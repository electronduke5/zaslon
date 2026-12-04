# Zaslon

A kill switch for apps. When the VPN drops, the IP changes or the internet is
gone, Zaslon pauses the apps you chose in a fraction of a second. When an
allowed IP is back, they carry on as if nothing happened. The rest of your
computer keeps working.

Zaslon is a fork of [Kordon](https://github.com/ef1m03/kordon) 1.2.2 by
Efimov Dev (GPL-3.0). The full guide is in Russian: [README.md](README.md).

## Install

macOS and Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.ps1 | iex
```

Or grab the files from the [latest release](https://github.com/electronduke5/zaslon/releases/latest).
The builds aren't notarized, so a manual first launch on macOS needs
*right click → Open* (on macOS 15+: *System Settings → Privacy & Security →
Open Anyway*). The install scripts avoid that and check SHA-256.

## What it does

- Pauses (SIGSTOP / NtSuspendProcess) the chosen apps and everything they
  started on a network change, checks the external IP with several
  independent services, and resumes them when the IP is allowed.
- Allowed IPs, subnets and countries; per-app rules; rule profiles; trusted
  networks (home without VPN, cafés only with it).
- Catches IPv6 and DNS leaks, checks what the AI services themselves see,
  warns about a time zone that gives the VPN away.
- Apps by task: AI, work, freelance, crypto, media, chat; the browser
  extension pauses only the matching sites.
- Tray window, a panel with stats and history, light and dark theme,
  one-click updates from this repository's releases.
- No accounts, no user count, no telemetry. The only requests are the IP and
  country checks, an optional DNS check and the update check to `api.github.com`.

Zaslon works at the app level, not the network level: a few milliseconds pass
between a network change and the pause. For a hard guarantee, turn on your
VPN client's own kill switch as well.

## Build

```bash
git clone https://github.com/electronduke5/zaslon && cd zaslon
go test ./...
./scripts/build-mac.sh                 # dist/Zaslon.app (macOS, Xcode CLT)
./scripts/build-windows.sh             # dist/zaslon-windows-*.exe
CGO_ENABLED=0 go build ./cmd/zaslon    # Linux
```

## License

[GPL-3.0](LICENSE). The Kordon name and logo belong to Efimov Dev and are not
used for this product ([NOTICE](NOTICE)); what changed is in [FORK.md](FORK.md).
