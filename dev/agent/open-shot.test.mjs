// Tests for the screenshot opener:
//
//   node --test dev/agent/open-shot.test.mjs
//
// The openers are stubs on PATH that log what they were handed, so nothing
// opens on the machine running the suite. WSL is the case that has broken:
// cmd.exe cannot resolve a Linux path, so a file has to arrive as its Windows
// path.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import {
  chmodSync,
  mkdtempSync,
  readFileSync,
  writeFileSync,
  existsSync,
  symlinkSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const SHOT = join(HERE, 'open-shot.sh')

// The commands the script needs besides an opener. PATH holds only these and
// the stubs, so a real xdg-open or wslview on the machine is never reached.
const BASICS = ['basename', 'dirname', 'grep', 'realpath', 'uname']

// sandbox(stubs) — a dir of stub commands, each appending "<name> <args>" to
// log.
function sandbox(stubs) {
  const dir = mkdtempSync(join(tmpdir(), 'open-shot-'))
  const log = join(dir, 'log')
  for (const name of BASICS) {
    const real = spawnSync('bash', ['-c', `command -v ${name}`], { encoding: 'utf8' }).stdout.trim()
    symlinkSync(real, join(dir, name))
  }
  for (const [name, body] of Object.entries(stubs)) {
    const file = join(dir, name)
    writeFileSync(file, `#!/bin/bash\n${body ?? `echo "${name} $*" >> ${log}`}\n`)
    chmodSync(file, 0o755)
  }
  const png = join(dir, 'shot.png')
  writeFileSync(png, '')
  return { dir, log, png }
}

function run(box, args, env = {}) {
  return spawnSync('/bin/bash', [SHOT, ...args], {
    encoding: 'utf8',
    env: { PATH: box.dir, ...env },
  })
}

const logged = box => (existsSync(box.log) ? readFileSync(box.log, 'utf8').trim().split('\n') : [])

test('on WSL a file reaches cmd.exe as its Windows path', () => {
  const box = sandbox({
    'cmd.exe': null,
    wslpath: `echo "C:\\\\shots\\\\$(basename "$2")"`,
  })
  const r = run(box, [box.png], { WSL_DISTRO_NAME: 'Ubuntu' })
  assert.equal(r.status, 0, r.stderr)
  assert.deepEqual(logged(box), ['cmd.exe /c start  C:\\shots\\shot.png'])
})

test('every file given is opened, in order', () => {
  const box = sandbox({ 'cmd.exe': null, wslpath: 'echo "W:$2"' })
  const second = join(box.dir, 'second.png')
  writeFileSync(second, '')
  const r = run(box, [box.png, second], { WSL_DISTRO_NAME: 'Ubuntu' })
  assert.equal(r.status, 0, r.stderr)
  assert.deepEqual(logged(box), [`cmd.exe /c start  W:${box.png}`, `cmd.exe /c start  W:${second}`])
})

test('a missing file fails by name and opens nothing', () => {
  const box = sandbox({ 'cmd.exe': null, wslpath: 'echo "W:$2"' })
  const r = run(box, [box.png, join(box.dir, 'gone.png')], { WSL_DISTRO_NAME: 'Ubuntu' })
  assert.equal(r.status, 1)
  assert.match(r.stderr, /no such screenshot: .*gone\.png/)
  assert.deepEqual(logged(box), [])
})

test('no arguments is a usage error', () => {
  const box = sandbox({})
  const r = run(box, [])
  assert.equal(r.status, 2)
  assert.match(r.stderr, /usage/)
})

test('with no opener on PATH it fails and says so', () => {
  const box = sandbox({})
  const r = run(box, [box.png], { WSL_DISTRO_NAME: 'Ubuntu' })
  assert.notEqual(r.status, 0)
  assert.match(r.stderr, /no opener found/)
})
