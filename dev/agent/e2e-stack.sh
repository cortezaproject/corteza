#!/usr/bin/env bash
# The stack a whole e2e run uses: this checkout's code on an empty database.
#
#   e2e-stack.sh run CMD...   bring the stack up, run CMD in client/web/unify
#                             with the run's environment, take the stack down
#   e2e-stack.sh on CMD...    run CMD against a stack a run left up (E2E_KEEP=1)
#   e2e-stack.sh down         stop a stack a run left behind and drop its database
#
# The API and Corredor are this checkout's working tree, uncommitted edits
# included. The database is created empty, provisioned by the API's own boot,
# and holds one user: the e2e administrator of client/web/unify/.env.e2e.
# The checkout's own server, webapp and data are not used.
#
# E2E_KEEP=1 leaves the stack and its database up after the run.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev/agent/common.sh
. "$HERE/common.sh"

ROOT="$(cd "$HERE/../.." && pwd)"
UNIFY="$ROOT/client/web/unify"
RUN="$ROOT/.run/e2e"

die() {
  echo "e2e-stack: $*" >&2
  exit 1
}
say() { echo "e2e-stack: $*" >&2; }

env_of() { # env_of FILE KEY — the value of KEY in a dotenv file, unquoted
  sed -n -E "s/^$2=[\"']?([^\"']*)[\"']?[[:space:]]*\$/\\1/p" "$1" 2>/dev/null | tail -1
}

SERVER_ENV="$ROOT/server/.env"
[[ -f "$SERVER_ENV" ]] || die "no server/.env in $ROOT"
[[ -f "$UNIFY/.env.e2e" ]] || die "no client/web/unify/.env.e2e — copy .env.e2e.example and fill it"

# Ports sit beside the checkout's own, so two checkouts' runs do not collide.
OWN_API="$(env_of "$SERVER_ENV" HTTP_ADDR)"
OWN_API="${OWN_API##*:}"
[[ "$OWN_API" =~ ^[0-9]+$ ]] || die "cannot read the API port from HTTP_ADDR in server/.env"
API=$((OWN_API + 50))
WEB=$((API + 5000))
CORREDOR=$((50000 + API))

DSN="$(env_of "$SERVER_ENV" DB_DSN)"
[[ "$DSN" =~ ^([a-z]+)://([^:@/]*)(:([^@/]*))?@([^:/?]+)(:([0-9]+))?/([^?]+)(\?.*)?$ ]] ||
  die "cannot read DB_DSN in server/.env"
DB_SCHEME="${BASH_REMATCH[1]}" DB_USER="${BASH_REMATCH[2]}" DB_PASS="${BASH_REMATCH[4]}"
DB_HOST="${BASH_REMATCH[5]}" DB_PORT="${BASH_REMATCH[7]:-5432}" DB_QUERY="${BASH_REMATCH[9]}"
DB="${BASH_REMATCH[8]}_e2e"
E2E_DSN="$DB_SCHEME://$DB_USER${DB_PASS:+:$DB_PASS}@$DB_HOST:$DB_PORT/$DB$DB_QUERY"

pg() { PGPASSWORD="$DB_PASS" "$@" -w -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER"; }

stop_pid() { # stop_pid PIDFILE — the service and everything it started
  local pid
  pid="$(cat "$1" 2>/dev/null || true)"
  [[ -n "$pid" ]] || return 0
  kill -TERM -- "-$pid" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true
  rm -f "$1"
}

down() {
  stop_pid "$RUN/api.pid"
  stop_pid "$RUN/corredor.pid"
  local i
  for ((i = 0; i < 50; i++)); do
    port_busy "$API" || break
    sleep 0.2
  done
  pg dropdb --if-exists "$DB" >/dev/null 2>&1 || true
}

start() { # start PIDFILE LOGFILE DIR CMD...
  local pidfile="$1" logfile="$2" dir="$3"
  shift 3
  (cd "$dir" && new_session bash -c 'echo $$ >"$1"; shift; exec "$@"' _ "$pidfile" "$@" \
    >"$logfile" 2>&1 &) >/dev/null 2>&1 </dev/null
}

wait_port() { # wait_port PORT SECONDS
  local i
  for ((i = 0; i < $2 * 5; i++)); do
    port_busy "$1" && return 0
    sleep 0.2
  done
  return 1
}

# The PDF renderer is a container this script does not own: used when it
# answers, started when docker has it, and otherwise the PDF tests are skipped.
pdf_renderer() {
  local addr
  addr="$(env_of "$SERVER_ENV" TEMPLATE_RENDERER_GOTENBERG_ADDRESS)"
  addr="${addr:-http://localhost:3124}"
  curl -fsS -m 3 "$addr/health" >/dev/null 2>&1 && return 0
  if command -v docker >/dev/null 2>&1 && docker start gotenberg >/dev/null 2>&1; then
    local i
    for ((i = 0; i < 30; i++)); do
      curl -fsS -m 2 "$addr/health" >/dev/null 2>&1 && return 0
      sleep 0.5
    done
  fi
  return 1
}

up() {
  mkdir -p "$RUN/corredor-bundles" "$RUN/store"
  port_busy "$API" && die "port $API is in use — a run is going, or one was left up: 'e2e-stack.sh down'"
  port_busy "$WEB" && die "port $WEB is in use — a run is going, or one was left up"

  say "building the API from $ROOT"
  (cd "$ROOT/server" && go build -o "$RUN/api" ./cmd/human) || die "the API does not build"

  pg dropdb --if-exists "$DB" >/dev/null 2>&1 || true
  pg createdb "$DB" || die "cannot create database $DB"

  export DB_DSN="$E2E_DSN"
  export HTTP_ADDR=":$API" DOMAIN="localhost:$API" DOMAIN_WEBAPP="localhost:$WEB"
  export STORAGE_PATH="$RUN/store"
  export FEDERATION_ENABLED=true
  export APIGW_PROFILER_ENABLED=true APIGW_PROFILER_GLOBAL=true
  export LOCALE_LANGUAGES="en,fr,he,sl"
  export CORREDOR_ENABLED=true CORREDOR_ADDR="localhost:$CORREDOR"

  # The administrator and the fixture the Corredor fixture scripts work on go
  # in before anything serves: the scripts name that user and that namespace
  # when the API loads them.
  local user pass
  user="$(env_of "$UNIFY/.env.e2e" E2E_USER)"
  pass="$(env_of "$UNIFY/.env.e2e" E2E_PASS)"
  [[ -n "$user" && -n "$pass" ]] || die "E2E_USER / E2E_PASS are not set in client/web/unify/.env.e2e"
  rm -rf "$RUN/fixture"
  mkdir -p "$RUN/fixture"
  cp "$ROOT/dev/fixtures/agent-sandbox"/* "$RUN/fixture"/
  rm -f "$RUN/fixture/ui.json"
  (cd "$ROOT/server" &&
    CORREDOR_ENABLED=false "$RUN/api" users add "$user" --password "$pass" --role super-admin &&
    CORREDOR_ENABLED=false "$RUN/api" import --skip-existing "$RUN/fixture") \
    >"$RUN/provision.log" 2>&1 || die "cannot prepare the database — see $RUN/provision.log"

  # Corredor listens before the API boots: enabled, the API refuses to start
  # when nothing answers.
  [[ -d "$ROOT/corredor/node_modules" ]] || die "corredor has no node_modules — run 'pnpm install' in $ROOT"
  start "$RUN/corredor.pid" "$RUN/corredor.log" "$ROOT/corredor" \
    env CORREDOR_ENVIRONMENT=dev \
    CORREDOR_ADDR="localhost:$CORREDOR" \
    CORREDOR_SERVER_CERTIFICATES_ENABLED=false \
    CORREDOR_LOG_PRETTY=true \
    CORREDOR_EXT_SEARCH_PATHS="$ROOT/dev/fixtures/corredor:$ROOT/corredor/usr:$ROOT/corredor/usr/*" \
    CORREDOR_EXT_DEPENDENCIES_AUTO_UPDATE=false \
    CORREDOR_BUNDLER_OUTPUT_PATH="$RUN/corredor-bundles" \
    CORREDOR_EXEC_CSERVERS_API_HOST="localhost:$API" \
    CORREDOR_EXEC_CSERVERS_API_BASEURL_TEMPLATE='http://{host}/api/{service}' \
    CORREDOR_EXEC_CTX_FRONTEND_BASEURL="http://localhost:$WEB" \
    pnpm serve
  wait_port "$CORREDOR" 60 || die "Corredor did not come up on :$CORREDOR — see $RUN/corredor.log"

  start "$RUN/api.pid" "$RUN/api.log" "$ROOT/server" "$RUN/api" serve-api
  local i ok=""
  for ((i = 0; i < 300; i++)); do
    if curl -fsS -m 2 "http://localhost:$API/healthcheck" >/dev/null 2>&1; then
      ok=1
      break
    fi
    sleep 0.3
  done
  [[ -n "$ok" ]] || die "the API did not come up on :$API — see $RUN/api.log"

  # The fixture's pages are built over REST, where its block refs resolve.
  local token
  token="$(cd "$ROOT/server" && "$RUN/api" auth jwt "$user" --scope profile --scope api 2>&1 |
    grep -Eom1 'ey[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+')" ||
    die "cannot mint a token for the e2e administrator"
  HUMAN_API="http://localhost:$API/api" HUMAN_TOKEN="$token" \
    python3 "$HERE/pagebuild.py" agent-sandbox "$ROOT/dev/fixtures/agent-sandbox/ui.json" \
    >>"$RUN/provision.log" 2>&1 || die "cannot build the fixture's pages — see $RUN/provision.log"

  say "up: API :$API, Corredor :$CORREDOR, database $DB, webapp to be served on :$WEB"
}

cmd_run() {
  [[ $# -gt 0 ]] || die "run needs a command"
  if [[ "${E2E_KEEP:-}" == 1 ]]; then
    trap 'say "left up (E2E_KEEP=1): API :'"$API"', database '"$DB"'. Run a spec against it with: e2e-stack.sh on npx playwright test <spec>; remove it with: e2e-stack.sh down"' EXIT
  else
    trap down EXIT
  fi
  up

  play "$@"
}

# play CMD... — CMD in client/web/unify with the run's environment
play() {
  local allow=""
  if ! pdf_renderer; then
    allow="pdf"
    say "WARNING: the PDF renderer (gotenberg) is not running and docker could not start it, so the PDF export tests are skipped in this run."
  fi

  local rc=0
  (cd "$UNIFY" &&
    E2E_BUILD=1 E2E_STRICT=1 E2E_ALLOW_SKIP="$allow" \
      E2E_BASE_URL="http://localhost:$WEB" \
      E2E_API_URL="http://localhost:$API/api" \
      E2E_AUTH_URL="http://localhost:$API/auth" \
      "$@") || rc=$?

  [[ -z "$allow" ]] || say "WARNING: the PDF renderer (gotenberg) is not running and docker could not start it, so the PDF export tests are skipped in this run."
  return "$rc"
}

case "${1:-}" in
  run)
    shift
    cmd_run "$@"
    ;;
  on)
    shift
    port_busy "$API" || die "no stack is up — 'E2E_KEEP=1 e2e-stack.sh run …' leaves one"
    play "$@"
    ;;
  down)
    down
    say "down"
    ;;
  *)
    die "usage: e2e-stack.sh run CMD... | on CMD... | down"
    ;;
esac
