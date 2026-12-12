#!/usr/bin/env bash
#
# The Go tests a landing must pass: the packages a branch changes, and the
# integration suites under server/tests/.
#
#   go-gate.sh CHECKOUT [BASE]   run them on CHECKOUT; exit 1 naming what failed
#   go-gate.sh --packages ROOT   the packages for the file list on stdin
#
# The files are what CHECKOUT's HEAD changes since its merge base with BASE
# (default main). A branch that changes nothing under server/ or locale/ has no
# Go to gate and passes. Each .go file under server/ names the package of its
# directory while that directory still holds Go files (a deleted package is
# skipped, vendor/ and testdata/ are not ours to test); ./tests/... is always
# added. The run is the suites' own default, in-memory SQLite (INTEGRATION_DSN
# is unset for it); a pull request runs the whole set on PostgreSQL
# (checks.yml, job server). The Go test cache is kept.
#
# Log: dev/agent/.state/go-gate/<checkout name>.log

set -euo pipefail

AGENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$AGENT_DIR/tty.sh"

# go_packages ROOT — reads repo-relative paths on stdin, prints the packages
# to test (relative to ROOT/server), one per line; nothing when no path is
# under server/ or locale/.
go_packages() {
  local root="$1" f dir gate="" pkgs=""
  while IFS= read -r f; do
    [[ "$f" == server/* || "$f" == locale/* ]] && gate=1
    [[ "$f" == server/*.go ]] || continue
    dir="$(dirname "${f#server/}")"
    case "/$dir/" in */vendor/* | */testdata/* | /tests/*) continue ;; esac
    compgen -G "$root/server/$dir/*.go" >/dev/null || continue
    [[ "$dir" == . ]] && pkgs+=$'.\n' || pkgs+="./$dir"$'\n'
  done
  [[ -n "$gate" ]] || return 0
  printf '%s./tests/...\n' "$pkgs" | sort -u
}

if [[ "${1:-}" == "--packages" ]]; then
  [[ -n "${2:-}" ]] || {
    bad "usage: go-gate.sh --packages ROOT < files"
    exit 2
  }
  go_packages "$2"
  exit 0
fi

[[ -n "${1:-}" ]] || {
  bad "usage: go-gate.sh CHECKOUT [BASE]"
  exit 2
}
checkout="$(cd "$1" && pwd)"
base="${2:-main}"

section "Go tests on $checkout"

files="$(git -C "$checkout" diff --name-only --no-renames "$base...HEAD")"
pkgs="$(go_packages "$checkout" <<<"$files")"
if [[ -z "$pkgs" ]]; then
  step skipped "nothing under server/ or locale/ changes against $base"
  exit 0
fi

logs="$AGENT_DIR/.state/go-gate"
mkdir -p "$logs"
log="$logs/$(basename "$checkout").log"
note "$(tr '\n' ' ' <<<"$pkgs")"

start=$SECONDS
# shellcheck disable=SC2086 # one package per word
if (cd "$checkout/server" && env -u INTEGRATION_DSN go test $pkgs) >"$log" 2>&1; then
  step passed "$(grep -c . <<<"$pkgs") package patterns $(paint "$C_DIM" "$((SECONDS - start))s")"
  exit 0
fi

bad "Go tests fail against $base"
# The failing packages and tests, build errors and panics by name.
grep -E '^[[:space:]]*--- FAIL|^FAIL[[:space:]]|^# |^panic:' "$log" | sed 's/^/      /' >&2 || true
note "log: $log"
exit 1
