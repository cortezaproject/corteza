// Tests for the local run of GitHub's Checks workflow:
//
//   node --test dev/agent/ci.test.mjs
//
// A job that needs a service container (the server job's PostgreSQL) runs on
// GitHub only; ci.sh runs the others and says which it skipped.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { copyFileSync, mkdirSync, mkdtempSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))

test('a job that declares services is skipped, the others run', () => {
  const root = mkdtempSync(join(tmpdir(), 'ci-'))
  mkdirSync(join(root, 'dev', 'agent'), { recursive: true })
  for (const f of ['ci.sh', 'tty.sh']) copyFileSync(join(HERE, f), join(root, 'dev', 'agent', f))
  mkdirSync(join(root, '.github', 'workflows'), { recursive: true })
  writeFileSync(
    join(root, '.github', 'workflows', 'checks.yml'),
    `jobs:
  plain:
    name: 'Plain'
    steps:
      - name: 'Mark'
        run: touch ran-plain
  server:
    name: 'Server'
    services:
      postgres:
        image: postgres:16
    steps:
      - name: 'Test server'
        run: touch ran-server && exit 1
`,
  )
  const run = spawnSync('bash', [join(root, 'dev', 'agent', 'ci.sh'), root])
  const out = run.stdout.toString()
  assert.equal(run.status, 0, run.stderr.toString())
  assert.match(out, /Plain/)
  assert.match(out, /Server skipped: its services run on GitHub only/)
  assert.equal(spawnSync('test', ['-e', join(root, 'ran-plain')]).status, 0)
  assert.notEqual(spawnSync('test', ['-e', join(root, 'ran-server')]).status, 0)
})
