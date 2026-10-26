#!/usr/bin/env bash
#
# open_target <path|url> — hand a file or URL to the desktop's default opener.
# Sourced by open-webapp.sh and open-shot.sh.
#
# WSL is checked before xdg-open because a WSL box usually has xdg-open and no
# Linux viewer for it to reach, so trying it first succeeds silently and opens
# nothing. On WSL a file path is handed over as its Windows path; cmd.exe
# cannot resolve a Linux one.

open_target() {
  local target="$1" opener openers
  if [[ -n "${WSL_DISTRO_NAME:-}" ]] || grep -qi microsoft /proc/version 2>/dev/null; then
    openers=(wslview cmd.exe xdg-open)
  elif [[ "$(uname -s)" == Darwin ]]; then
    openers=(open)
  else
    openers=(xdg-open)
  fi

  for opener in "${openers[@]}"; do
    command -v "$opener" >/dev/null 2>&1 || continue
    if [[ "$opener" == cmd.exe ]]; then
      [[ -e "$target" ]] && target="$(wslpath -w "$(realpath "$target")")"
      (cd /mnt/c 2>/dev/null || true; "$opener" /c start "" "$target" </dev/null >/dev/null 2>&1)
    else
      "$opener" "$target" >/dev/null 2>&1
    fi
    return 0
  done

  echo "no opener found (${openers[*]}) — open $target yourself" >&2
  return 1
}
