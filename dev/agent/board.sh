#!/usr/bin/env bash
#
# The peer board: what every checkout on this machine is changing, what the
# session driving it says it is doing, issues raised for everybody, and mail.
#
#   board.sh [show] [--json] [--fresh]       every checkout, its session, overlaps
#   board.sh set --task T [--files G,G]      declare this checkout's task and files
#   board.sh clear                           drop the declaration
#   board.sh issue TEXT [--ttl 4h] [--files F,F]   tell every session something is wrong
#   board.sh resolve ID [--note N]           close an issue
#   board.sh send TO TEXT                    mail a worktree or a session by name
#   board.sh inbox [--all]                   read this session's mail
#   board.sh hook start|prompt|edit          Claude Code hook entry points (stdin JSON)
#
# set, clear, issue and send act for the checkout this session drives — the
# worktree this script was run from, else the one worktree the session owns,
# else the primary; --wt NAME picks one. Bug claims are `backlog.sh claim`.
#
# Deliberately not sourcing common.sh: the hooks run on every prompt and edit,
# and nothing here talks to the dev server.
set -euo pipefail
exec python3 "$(dirname "${BASH_SOURCE[0]}")/board.py" "$@"
