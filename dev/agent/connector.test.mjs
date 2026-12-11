// node --test dev/agent/connector.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { copyFileSync, mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))

// A fake api.sh: logs each call's method and path, answers `connector.sh run`'s
// calls, and refuses the TAQ create the way api.sh does when FAKE_REFUSE is set.
const fakeAPI = `#!/usr/bin/env bash
[[ "$1" == "--json" ]] && shift
echo "$1 $2" >>"$FAKE_LOG"
case "$1 $2" in
"GET /system/configured-connections/"*) echo '{"response":{"connectionID":"7"}}' ;;
"GET /system/connections/7") echo '{"response":{"operations":[{"handle":"get-tasks-by-list","input":[{"name":"tasklist","type":"String"}]}]}}' ;;
"POST /automation/ng-automation/")
  if [[ -n "\${FAKE_REFUSE:-}" ]]; then
    echo '{"response":{"automationID":"42","issues":[{"severity":"error","message":"unknown parameter tasklist is used"}]}}'
    exit 1
  fi
  echo '{"response":{"automationID":"42"}}' ;;
"POST /automation/ng-automation/42/exec") echo '{"response":{"executionID":"5","status":"completed"}}' ;;
"GET /automation/ng-automation/42/execution/5/trace") echo '{"response":[{"handle":"op","output":{"taskId":"t-1"}}]}' ;;
"DELETE /automation/ng-automation/42") echo '{"success":{}}' ;;
*) echo '{"error":{"message":"unexpected"}}'; exit 1 ;;
esac
`

// run copies connector.sh and what it sources into a scratch checkout beside
// the fake api.sh, runs `connector.sh run`, and returns its result and calls.
function run(env = {}) {
  const root = mkdtempSync(join(tmpdir(), 'connector-test-'))
  try {
    const agent = join(root, 'repo', 'dev', 'agent')
    mkdirSync(agent, { recursive: true })
    spawnSync('git', ['init', '-q', join(root, 'repo')])
    for (const f of ['connector.sh', 'common.sh', 'stack.sh', 'tty.sh']) copyFileSync(join(here, f), join(agent, f))
    writeFileSync(join(agent, 'api.sh'), fakeAPI, { mode: 0o755 })
    const log = join(root, 'calls.log')
    writeFileSync(log, '')

    const res = spawnSync('bash', [join(agent, 'connector.sh'), 'run', '1', 'get-tasks-by-list', 'tasklist=@default'], {
      encoding: 'utf8',
      env: { ...process.env, ...env, HUMAN_API: 'http://localhost:9/api', FAKE_LOG: log },
    })
    return { ...res, calls: readFileSync(log, 'utf8').trim().split('\n') }
  } finally {
    rmSync(root, { recursive: true, force: true })
  }
}

test('a refused TAQ is reported and deleted', () => {
  const res = run({ FAKE_REFUSE: '1' })
  assert.equal(res.status, 1)
  assert.match(res.stderr, /get-tasks-by-list refused: unknown parameter tasklist is used/)
  assert.equal(res.calls.at(-1), 'DELETE /automation/ng-automation/42')
  assert.ok(!res.calls.some((c) => c.endsWith('/exec')), 'a refused TAQ is not run')
})

test('a run prints its trace and deletes its TAQ', () => {
  const res = run()
  assert.equal(res.status, 0, res.stderr)
  assert.deepEqual(JSON.parse(res.stdout), { status: 'completed', output: { taskId: 't-1' } })
  assert.equal(res.calls.at(-1), 'DELETE /automation/ng-automation/42')
})
