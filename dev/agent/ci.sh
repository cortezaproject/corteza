#!/usr/bin/env bash
#
# What GitHub's Checks workflow runs, run on a checkout of this machine.
#
#   ci.sh [CHECKOUT]     every job of CHECKOUT's checks.yml; exit 1 if one fails
#
# The steps come from the checkout's own .github/workflows/checks.yml, so this
# runs what CI would run on that tree. Jobs run side by side as on GitHub, the
# steps of a job one after another, and a job stops at its first failing step.
# CI's dependency install is not run (it reinstalls without scripts, which
# would rebuild a working node_modules): the checkout is brought up to its
# lockfile instead. A job that declares services: (the server job's
# PostgreSQL, the whole Go set) runs on GitHub only and is skipped here; what
# a landing runs of Go is go-gate.sh.
#
# Logs: dev/agent/.state/ci/<checkout name>/<job>-<step>.log

set -euo pipefail

AGENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$AGENT_DIR/tty.sh"

checkout="${1:-$(git rev-parse --show-toplevel)}"
checkout="$(cd "$checkout" && pwd)"
workflow="$checkout/.github/workflows/checks.yml"
[[ -f "$workflow" ]] || {
  bad "no checks workflow at $workflow"
  exit 2
}

logs="$AGENT_DIR/.state/ci/$(basename "$checkout")"
rm -rf "$logs"
mkdir -p "$logs"

export CI=true

# One line per step: job id, job name, step number, step name, working
# directory, and the command base64-encoded so it stays on one line.
plan="$(
  python3 - "$workflow" "$logs/skipped" <<'PY'
import base64, sys, yaml
wf = yaml.safe_load(open(sys.argv[1]))
skipped = open(sys.argv[2], "w")
for job_id, job in (wf.get("jobs") or {}).items():
    if job.get("services"):
        print(job.get("name", job_id), file=skipped)
        continue
    for n, s in enumerate(job.get("steps") or [], 1):
        run = s.get("run")
        if not run or run.lstrip().startswith("pnpm install"):
            continue
        cmd = base64.b64encode(run.encode()).decode()
        print("\t".join([job_id, job.get("name", job_id), str(n), s.get("name", run.splitlines()[0]),
                         s.get("working-directory", "."), cmd]))
PY
)"
[[ -n "$plan" ]] || {
  bad "$workflow has no steps to run"
  exit 2
}

section "checks.yml on $checkout"

if [[ -f "$checkout/pnpm-lock.yaml" ]]; then
  (cd "$checkout" && pnpm install --frozen-lockfile --prefer-offline) >"$logs/install.log" 2>&1 || {
    bad "dependencies do not install from the lockfile — log: $logs/install.log"
    tail -15 "$logs/install.log" | sed 's/^/      /' >&2
    exit 1
  }
fi

# run_job ID — the job's steps in order; writes ID.result: "ok" or the failing
# step's name and log.
run_job() {
  local id="$1" name n step dir cmd log
  while IFS=$'\t' read -r _ name n step dir cmd; do
    log="$logs/$id-$n.log"
    if ! (cd "$checkout/$dir" && base64 -d <<<"$cmd" | bash -e) >"$log" 2>&1; then
      printf 'fail\t%s\t%s\n' "$step" "$log" >"$logs/$id.result"
      return
    fi
  done < <(awk -F'\t' -v id="$id" '$1 == id' <<<"$plan")
  printf 'ok\n' >"$logs/$id.result"
}

jobs="$(cut -f1 <<<"$plan" | awk '!seen[$0]++')"
start=$SECONDS
for id in $jobs; do run_job "$id" & done
wait

failed=0
for id in $jobs; do
  name="$(awk -F'\t' -v id="$id" '$1 == id {print $2; exit}' <<<"$plan")"
  steps="$(awk -F'\t' -v id="$id" '$1 == id' <<<"$plan" | wc -l)"
  IFS=$'\t' read -r verdict step log <"$logs/$id.result"
  if [[ "$verdict" == ok ]]; then
    step "$name" "$(paint "$C_DIM" "$steps steps")"
  else
    failed=1
    bad "$name — $step"
    note "log: $log"
    tail -15 "$log" | sed 's/^/      /' >&2
  fi
done
while IFS= read -r name; do
  note "$name skipped: its services run on GitHub only"
done <"$logs/skipped"
note "$((SECONDS - start))s"

exit "$failed"
