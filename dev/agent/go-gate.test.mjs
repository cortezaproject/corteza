// Tests for the Go step of a landing:
//
//   node --test dev/agent/go-gate.test.mjs
//
// The package list is a function of the changed files and the tree they land
// in; the run is checked with a stub `go` on PATH, so no Go is compiled.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import {
  chmodSync,
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))

// A checkout holding the given files, with go-gate.sh in its dev/agent so
// its logs stay inside it.
function tree(files) {
  const root = mkdtempSync(join(tmpdir(), 'go-gate-'))
  for (const [path, body] of Object.entries(files)) {
    mkdirSync(dirname(join(root, path)), { recursive: true })
    writeFileSync(join(root, path), body)
  }
  mkdirSync(join(root, 'dev', 'agent'), { recursive: true })
  for (const f of ['go-gate.sh', 'tty.sh'])
    copyFileSync(join(HERE, f), join(root, 'dev', 'agent', f))
  return root
}

const packages = (root, changed) =>
  execFileSync('bash', [join(root, 'dev/agent/go-gate.sh'), '--packages', root], {
    input: changed.join('\n') + '\n',
  })
    .toString()
    .split('\n')
    .filter(Boolean)

const SERVER = {
  'server/pkg/a/a.go': 'package a\n',
  'server/pkg/a/testdata/t.go': 'package t\n',
  'server/pkg/b/notes.txt': 'no Go left here\n',
  'server/store/tests/s_test.go': 'package tests\n',
  'server/tests/system/x_test.go': 'package system\n',
  'server/vendor/v/v.go': 'package v\n',
}

test('a changed .go file names its package, and server/tests/ is always added', () => {
  const root = tree(SERVER)
  assert.deepEqual(
    packages(root, [
      'server/pkg/a/a.go',
      'server/pkg/a/a_test.go',
      'server/store/tests/s_test.go',
      'README.md',
    ]),
    ['./pkg/a', './store/tests', './tests/...'],
  )
})

test('a deleted package, vendor/, testdata/ and server/tests/ add no package of their own', () => {
  const root = tree(SERVER)
  assert.deepEqual(
    packages(root, [
      'server/pkg/b/gone.go',
      'server/pkg/c/c.go',
      'server/vendor/v/v.go',
      'server/pkg/a/testdata/t.go',
      'server/tests/system/x_test.go',
    ]),
    ['./tests/...'],
  )
})

test('a translation or a non-Go server file runs server/tests/ alone', () => {
  const root = tree(SERVER)
  assert.deepEqual(packages(root, ['locale/en/human-webapp/x.yaml']), ['./tests/...'])
  assert.deepEqual(packages(root, ['server/system/rest.yaml']), ['./tests/...'])
})

test('a change with nothing under server/ or locale/ has no Go to gate', () => {
  const root = tree(SERVER)
  assert.deepEqual(packages(root, ['client/web/unify/src/x.vue', 'docs/x.md']), [])
})

// A git checkout whose branch changes the given files against main, and a
// stub `go` that records its arguments and exits as told.
function branch(changed, goExit) {
  const root = tree(SERVER)
  const git = (...a) => execFileSync('git', ['-C', root, ...a], { stdio: 'pipe' })
  git('init', '-q', '-b', 'main')
  git('-c', 'user.name=t', '-c', 'user.email=t@t', 'add', '.')
  git('-c', 'user.name=t', '-c', 'user.email=t@t', 'commit', '-qm', 'base')
  git('checkout', '-qb', 'work')
  for (const [path, body] of Object.entries(changed)) {
    mkdirSync(dirname(join(root, path)), { recursive: true })
    writeFileSync(join(root, path), body)
  }
  git('-c', 'user.name=t', '-c', 'user.email=t@t', 'add', '.')
  git('-c', 'user.name=t', '-c', 'user.email=t@t', 'commit', '-qm', 'work')

  const bin = mkdtempSync(join(tmpdir(), 'go-gate-bin-'))
  const calls = join(bin, 'calls')
  writeFileSync(
    join(bin, 'go'),
    `#!/usr/bin/env bash
echo "$PWD|\${INTEGRATION_DSN-unset}|$*" >>'${calls}'
if [[ ${goExit} -ne 0 ]]; then
  echo '--- FAIL: TestBroken (0.00s)'
  echo '    a_test.go:9: want 1, got 2'
  echo 'FAIL'
  echo 'FAIL	example.test/server/pkg/a	0.01s'
  echo 'ok  	example.test/server/tests/system	0.02s'
fi
exit ${goExit}
`,
  )
  chmodSync(join(bin, 'go'), 0o755)
  const run = spawnSync('bash', [join(root, 'dev/agent/go-gate.sh'), root, 'main'], {
    env: { ...process.env, PATH: `${bin}:${process.env.PATH}`, INTEGRATION_DSN: 'postgres://x' },
  })
  let recorded = []
  try {
    recorded = readFileSync(calls, 'utf8').split('\n').filter(Boolean)
  } catch {}
  return { root, run, calls: recorded, out: run.stdout.toString(), err: run.stderr.toString() }
}

test('a failing package refuses the landing and names the test', () => {
  const { root, run, calls, err } = branch({ 'server/pkg/a/a.go': 'package a\n\nvar X = 1\n' }, 1)
  assert.equal(run.status, 1)
  assert.deepEqual(calls, [`${join(root, 'server')}|unset|test ./pkg/a ./tests/...`])
  assert.match(err, /--- FAIL: TestBroken/)
  assert.match(err, /FAIL\texample\.test\/server\/pkg\/a/)
  assert.doesNotMatch(err, /tests\/system/)
})

test('passing packages let the landing through', () => {
  const { run, calls } = branch({ 'server/pkg/a/a.go': 'package a\n\nvar X = 1\n' }, 0)
  assert.equal(run.status, 0)
  assert.equal(calls.length, 1)
})

test('a webapp-only branch runs no Go', () => {
  const { run, calls, out } = branch({ 'client/web/unify/src/x.vue': '<template />\n' }, 1)
  assert.equal(run.status, 0)
  assert.deepEqual(calls, [])
  assert.match(out, /nothing under server\/ or locale\//)
})
