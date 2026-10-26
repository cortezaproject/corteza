#!/usr/bin/env bash
#
# Open this checkout's webapp in a browser.
#
# The URL comes from stack.sh rather than from a scan of listening ports: with
# several worktrees up, a scan cannot tell this checkout's vite from another
# lane's, and it picks whichever answers first.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev/agent/stack.sh
source "$HERE/stack.sh"
# shellcheck source=dev/agent/opener.sh
source "$HERE/opener.sh"

echo "webapp   $HUMAN_WEBAPP"

open_target "$HUMAN_WEBAPP" || true
