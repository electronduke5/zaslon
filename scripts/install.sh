#!/bin/sh
# Zaslon installer for macOS and Linux.
#
#   curl -fsSL https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/electronduke5/zaslon/main/scripts/install.sh | sh -s uninstall
#
# On macOS the app is downloaded with curl, so it carries no quarantine flag and
# Gatekeeper doesn't block it although it isn't notarized (that costs $99/year).
set -eu

REPO="electronduke5/zaslon"
BASE="https://github.com/$REPO/releases/latest/download"
ACTION="${1:-install}"

say() { printf '\033[1m%s\033[0m\n' "$*"; }

# verify FILE NAME: compares FILE with the NAME line of the release's SHA256SUMS.txt,
# so a file damaged or swapped on the way is never installed.
verify() {
  curl -fsSL "$BASE/SHA256SUMS.txt" -o "$1.sums"
  want="$(grep "  $2\$" "$1.sums" | cut -d' ' -f1)"
  if command -v sha256sum >/dev/null 2>&1; then got="$(sha256sum "$1" | cut -d' ' -f1)"
  else got="$(shasum -a 256 "$1" | cut -d' ' -f1)"; fi
  if [ -z "$want" ] || [ "$want" != "$got" ]; then
    echo "Контрольная сумма $2 не совпала - файл повреждён или подменён, ничего не установлено." >&2
    exit 1
  fi
}

AGENT="$HOME/Library/LaunchAgents/dev.local.zaslon.plist"

stop_running() {
  # Quitting through the menu would un-freeze apps; on update Zaslon does it at its next start.
  # The login item restarts Zaslon if it is just killed, so it is unloaded first.
  if [ "$(uname -s)" = Darwin ] && [ -f "$AGENT" ]; then
    launchctl bootout "gui/$(id -u)/dev.local.zaslon" 2>/dev/null || true
  fi
  pkill -x zaslon 2>/dev/null || true
  sleep 1
}

mac() {
  dest="/Applications"
  [ -w "$dest" ] || dest="$HOME/Applications"
  if [ "$ACTION" = "uninstall" ]; then
    stop_running
    rm -rf "$dest/Zaslon.app" "$HOME/Applications/Zaslon.app"
    rm -f "$AGENT"
    say "Zaslon удалён. Настройки остались в ~/Library/Application Support/Zaslon - удалите папку, если не нужны."
    return
  fi
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  say "Скачиваю Zaslon…"
  curl -fsSL "$BASE/Zaslon-macos.zip" -o "$tmp/Zaslon.zip"
  verify "$tmp/Zaslon.zip" Zaslon-macos.zip
  stop_running
  mkdir -p "$dest"
  rm -rf "$dest/Zaslon.app"
  ditto -x -k "$tmp/Zaslon.zip" "$dest"
  xattr -dr com.apple.quarantine "$dest/Zaslon.app" 2>/dev/null || true
  if [ -f "$AGENT" ]; then
    launchctl bootstrap "gui/$(id -u)" "$AGENT" 2>/dev/null || open "$dest/Zaslon.app"
  else
    open "$dest/Zaslon.app"
  fi
  say "Готово: Zaslon в $dest и уже в строке меню (зелёная точка рядом с часами)."
}

linux() {
  bin="$HOME/.local/bin"
  if [ "$ACTION" = "uninstall" ]; then
    stop_running
    rm -f "$bin/zaslon" "$HOME/.config/autostart/zaslon.desktop"
    say "Zaslon удалён. Настройки остались в ~/.config/zaslon."
    return
  fi
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) echo "Неподдерживаемая архитектура: $(uname -m)" >&2; exit 1 ;;
  esac
  mkdir -p "$bin"
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  say "Скачиваю Zaslon…"
  curl -fsSL "$BASE/zaslon-linux-$arch.tar.gz" -o "$tmp/zaslon.tar.gz"
  verify "$tmp/zaslon.tar.gz" "zaslon-linux-$arch.tar.gz"
  stop_running
  tar -xzf "$tmp/zaslon.tar.gz" -C "$bin" zaslon
  chmod +x "$bin/zaslon"
  "$bin/zaslon" autostart on
  nohup "$bin/zaslon" >/dev/null 2>&1 &
  say "Готово: $bin/zaslon запущен и стартует при входе."
}

case "$(uname -s)" in
  Darwin) mac ;;
  Linux) linux ;;
  *) echo "Для Windows (PowerShell): irm https://raw.githubusercontent.com/$REPO/main/scripts/install.ps1 | iex" >&2; exit 1 ;;
esac
