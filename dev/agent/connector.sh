#!/usr/bin/env bash
# Connector work against a local app store: run it, point a worktree at it,
# refresh the operation harness's snapshots, run one operation live.
#
# Usage:
#   connector.sh appstore up       build ../human-appstore-api and (re)start it
#   connector.sh appstore down     stop it
#   connector.sh appstore status   is it up, on which URL
#   connector.sh point             this worktree's server reads the local app
#                                  store: sets APPSTORE_URL/APPSTORE_API_KEY in
#                                  server/.env and restarts the worktree
#   connector.sh resync [HANDLE…]  take the app store's current definition into
#                                  the installed connectors (all catalog ones
#                                  when no handle is given)
#   connector.sh snapshot          write every app store connector to
#                                  server/system/service/testdata/connectors/
#   connector.sh run CONFIG_ID OP [NAME=VALUE…]
#                                  run operation OP of configured connection
#                                  CONFIG_ID through a temporary manual TAQ and
#                                  print the traced execution
#
# The app store embeds its catalog, so a catalog edit shows only after
# `appstore up` (which rebuilds) and `resync`. `point` refuses the primary:
# its server may be another session's.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

PRIMARY_REPO="$(git -C "$REPO_DIR" worktree list --porcelain | sed -n '1s/^worktree //p')"
APPSTORE_SRC="${HUMAN_APPSTORE_DIR:-$(dirname "$PRIMARY_REPO")/human-appstore-api}"
APPSTORE_STATE="$STATE_DIR/appstore"
APPSTORE_PORT="${HUMAN_APPSTORE_PORT:-18080}"
APPSTORE_URL="http://127.0.0.1:$APPSTORE_PORT"
SNAPSHOT_DIR="$SERVER_DIR/system/service/testdata/connectors"

die() {
  echo "connector.sh: $*" >&2
  exit 1
}

appstore_key() {
  mkdir -p "$APPSTORE_STATE"
  [[ -s "$APPSTORE_STATE/key" ]] || head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n' >"$APPSTORE_STATE/key"
  cat "$APPSTORE_STATE/key"
}

appstore_pid() {
  local pid
  pid="$(cat "$APPSTORE_STATE/pid" 2>/dev/null)" || return 1
  kill -0 "$pid" 2>/dev/null && echo "$pid"
}

port_busy() { (exec 3<>"/dev/tcp/127.0.0.1/$APPSTORE_PORT") 2>/dev/null; }

appstore_get() {
  curl -fsS -H "Authorization: Bearer $(appstore_key)" "$APPSTORE_URL$1"
}

cmd_appstore() {
  case "${1:-status}" in
  up)
    [[ -d "$APPSTORE_SRC" ]] || die "no app store checkout at $APPSTORE_SRC (set HUMAN_APPSTORE_DIR)"
    mkdir -p "$APPSTORE_STATE"
    (cd "$APPSTORE_SRC" && go build -o "$APPSTORE_STATE/appstore" ./cmd/server) || die "app store build failed"
    local pid
    if pid="$(appstore_pid)"; then
      kill "$pid"
      for ((i = 0; i < 50; i++)); do port_busy || break; sleep 0.1; done
    fi
    port_busy && die "port $APPSTORE_PORT is held by a process this script did not start"
    API_KEY="$(appstore_key)" HTTP_ADDR="127.0.0.1:$APPSTORE_PORT" \
      setsid nohup "$APPSTORE_STATE/appstore" >"$APPSTORE_STATE/log" 2>&1 &
    echo $! >"$APPSTORE_STATE/pid"
    for ((i = 0; i < 50; i++)); do port_busy && break; sleep 0.1; done
    port_busy || die "app store did not come up; see $APPSTORE_STATE/log"
    echo "app store up at $APPSTORE_URL (built from $APPSTORE_SRC @ $(git -C "$APPSTORE_SRC" rev-parse --short HEAD); log $APPSTORE_STATE/log)"
    ;;
  down)
    local pid
    pid="$(appstore_pid)" || {
      echo "app store not running"
      return 0
    }
    kill "$pid" && rm -f "$APPSTORE_STATE/pid"
    echo "app store stopped"
    ;;
  status)
    if appstore_pid >/dev/null; then
      echo "app store up at $APPSTORE_URL"
    else
      echo "app store down ('connector.sh appstore up')"
      return 1
    fi
    ;;
  *) die "appstore up|down|status" ;;
  esac
}

cmd_point() {
  [[ "$REPO_DIR" != "$PRIMARY_REPO" ]] || die "refusing the primary; run this from a worktree"
  appstore_pid >/dev/null || die "app store is down ('connector.sh appstore up')"
  local env="$SERVER_DIR/.env" key
  key="$(appstore_key)"
  for kv in "APPSTORE_URL=$APPSTORE_URL" "APPSTORE_API_KEY=$key"; do
    local name="${kv%%=*}"
    if grep -qE "^[[:space:]]*$name=" "$env"; then
      sed -i -E "s#^[[:space:]]*$name=.*#$kv#" "$env"
    else
      printf '\n%s\n' "$kv" >>"$env"
    fi
  done
  echo "server/.env now reads $APPSTORE_URL; restarting the worktree"
  (cd "$REPO_DIR" && "$AGENT_DIR/worktree.sh" down && "$AGENT_DIR/worktree.sh" up)
  echo "once the server answers (smoke.sh), 'connector.sh resync' takes the local definitions"
}

cmd_resync() {
  local list
  list="$("$AGENT_DIR/api.sh" --json GET '/system/connections/?limit=200')"
  python3 -c '
import json, sys
want = set(sys.argv[1:])
for c in json.load(sys.stdin)["response"]["set"]:
    if c.get("source") == "catalog" and (not want or c["handle"] in want):
        print(c["connectionID"], c["handle"])
' "$@" <<<"$list" | while read -r id handle; do
    "$AGENT_DIR/api.sh" --json POST "/system/connections/$id/resync" >/dev/null &&
      echo "resynced $handle ($id)"
  done
}

cmd_snapshot() {
  appstore_pid >/dev/null || die "app store is down ('connector.sh appstore up')"
  mkdir -p "$SNAPSHOT_DIR"
  appstore_get '/v1/connections?limit=500' | python3 -c '
import json, sys
d = json.load(sys.stdin)
for c in d if isinstance(d, list) else d.get("items", []):
    print(c["id"], c["handle"])
' | while read -r id handle; do
    # The app store's operation order changes with each start; sorted, a refresh diffs only on content.
    appstore_get "/v1/connections/$id/config" | python3 -c '
import json, sys
c = json.load(sys.stdin)
for key in ("operations", "resources"):
    if isinstance(c.get(key), list):
        c[key].sort(key=lambda x: x.get("handle", ""))
json.dump(c, sys.stdout, indent=2, ensure_ascii=False)
print()
' >"$SNAPSHOT_DIR/$handle.json"
    echo "wrote ${SNAPSHOT_DIR#"$REPO_DIR/"}/$handle.json"
  done
  # The repo's formatter owns JSON layout; a refresh then diffs only on content.
  (cd "$REPO_DIR/client/web/unify" && npx prettier --log-level warn --write "$SNAPSHOT_DIR"/*.json)
}

cmd_run() {
  [[ $# -ge 2 ]] || die "run CONFIG_ID OP [NAME=VALUE…]"
  local config="$1" op="$2" conn body taq
  shift 2
  conn="$("$AGENT_DIR/api.sh" --json GET "/system/configured-connections/$config" | json_get response.connectionID)" ||
    die "no configured connection $config"

  body="$(python3 -c '
import json, sys
conn, config, op, *pairs = sys.argv[1:]
args = [{"target": "configurationID", "value": config, "type": "ID"}]
for p in pairs:
    name, _, value = p.partition("=")
    args.append({"target": name, "value": value, "type": "String"})
print(json.dumps({
    "meta": {"short": "connector.sh run " + op},
    "enabled": True,
    "triggers": [{"triggerID": "1", "handle": "manual", "meta": {"short": "Manual"}, "enabled": True,
                  "resourceType": "compose:record", "eventType": "onManual", "constraints": []}],
    "steps": [{"stepID": "2", "handle": "op", "kind": "function",
               "ref": "conn_%s_%s" % (conn, op), "arguments": args}],
    "paths": [{"parentID": "1", "childID": "2"}],
}))
' "$conn" "$config" "$op" "$@")"

  # A TAQ the runtime refuses (an unknown input name) is stored all the same,
  # and api.sh exits non-zero on it: delete it before reporting why.
  local created=0
  taq="$("$AGENT_DIR/api.sh" --json POST /automation/ng-automation/ -H 'Content-Type: application/json' -d "$body")" || created=$?
  aid="$(json_get response.automationID <<<"$taq")" || die "TAQ not created: $taq"
  trap "\"$AGENT_DIR/api.sh\" --json DELETE /automation/ng-automation/$aid >/dev/null" EXIT
  if ((created != 0)); then
    die "$op refused: $(python3 -c '
import json, sys
issues = (json.loads(sys.argv[1]).get("response") or {}).get("issues") or []
print("; ".join(i.get("message", "") for i in issues if i.get("severity") == "error"))
' "$taq")"
  fi

  local exec eid
  exec="$("$AGENT_DIR/api.sh" --json POST "/automation/ng-automation/$aid/exec" \
    -H 'Content-Type: application/json' -d '{"wait":true,"trace":true}')" || die "not run: $exec"
  eid="$(json_get response.executionID <<<"$exec")" || die "not run: $exec"
  "$AGENT_DIR/api.sh" --json GET "/automation/ng-automation/$aid/execution/$eid/trace" |
    python3 -c '
import json, sys
run = json.loads(sys.argv[1])["response"]
frames = json.load(sys.stdin).get("response") or []
step = next((f for f in frames if f.get("handle") == "op"), {})
out = {"status": run.get("status"), "args": step.get("args"), "output": step.get("output"),
       "error": run.get("error") or step.get("error")}
print(json.dumps({k: v for k, v in out.items() if v not in (None, "")}, indent=2))
' "$exec" || die "no trace for execution $eid"
}

case "${1:-}" in
appstore) shift && cmd_appstore "$@" ;;
point) cmd_point ;;
resync) shift && cmd_resync "$@" ;;
snapshot) cmd_snapshot ;;
run) shift && cmd_run "$@" ;;
*) sed -n '2,25p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//' && exit 2 ;;
esac
