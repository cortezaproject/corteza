#!/usr/bin/env bash
# Print a valid bearer token for the local dev API (cached until near expiry).
# Prefers the oauth2 client_credentials flow via the dev_agent auth client;
# falls back to minting a JWT through the server CLI.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

EXP_FILE="$TOKEN_FILE-exp"

now=$(date +%s)
# Read once: another process may replace the file between a test and a read.
cached=$(cat "$TOKEN_FILE" 2>/dev/null || true)
expires=$(cat "$EXP_FILE" 2>/dev/null || echo 0)
if [[ -n "$cached" ]] && ((expires > now + 60)); then
  # trust but verify — CLI-minted tokens may live shorter than assumed
  if curl -sf -m 5 -H "Authorization: Bearer $cached" \
    "$HUMAN_AUTH/oauth2/info" >/dev/null 2>&1; then
    printf '%s\n' "$cached"
    exit 0
  fi
fi

save() { # $1=token $2=expires-in
  # Write-then-rename, not truncate-then-write: .state is shared by every
  # worktree, so a reader mid-refresh would otherwise get an empty or partial
  # token and fail as if it were unauthorised.
  local tmp="$TOKEN_FILE.$$"
  printf '%s' "$1" >"$tmp"
  chmod 600 "$tmp"
  mv -f "$tmp" "$TOKEN_FILE"
  printf '%s' $((now + $2)) >"$EXP_FILE.$$"
  mv -f "$EXP_FILE.$$" "$EXP_FILE"
  printf '%s\n' "$1"
}

mint_oauth() {
  [[ -f "$STATE_DIR/secret" ]] || return 1
  local resp tok exp
  resp=$(curl -sf -m 10 "$HUMAN_AUTH/oauth2/token" \
    -d grant_type=client_credentials \
    -d "client_id=$AGENT_CLIENT" \
    --data-urlencode "client_secret=$(cat "$STATE_DIR/secret")" \
    --data-urlencode "scope=$AGENT_SCOPE") || return 1
  tok=$(json_get access_token <<<"$resp") || return 1
  exp=$(json_get expires_in <<<"$resp") || exp=7200
  save "$tok" "$exp"
}

# note: the CLI prints the JWT to stderr (cobra default), hence 2>&1
mint_cli() {
  local tok
  tok=$(server_cli auth jwt "$AGENT_EMAIL" --scope profile --scope api 2>&1 |
    grep -Eom1 'ey[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+') || return 1
  [[ -n "$tok" ]] || return 1
  save "$tok" 7000
}

mint_oauth || mint_cli || {
  echo "failed to mint a token — run dev/agent/bootstrap.sh first" >&2
  exit 1
}
