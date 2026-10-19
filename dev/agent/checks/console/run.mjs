#!/usr/bin/env node
// Runs the browser suites against this checkout's stack, one at a time unless
// --jobs says otherwise (parallel runs overload the dev server): the console
// suites in this folder and the checks one level up. Each console suite makes
// its own throwaway project and deletes it when it is done, so suites share no
// data; a suite that fails is run once more, and only a second failure counts.
// Files starting with an underscore are shared code.
//
// Run: node dev/agent/checks/console/run.mjs                  every suite
//      node dev/agent/checks/console/run.mjs agents pages     just these
//      node dev/agent/checks/console/run.mjs --jobs 2         two at once
import { spawn } from 'node:child_process'
import { checkDir } from './_state.mjs'
import { mkdirSync, readdirSync, writeFileSync } from 'node:fs'
import { basename, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const drive = join(here, '..', '..', 'drive.mjs')
const logs = checkDir('logs')
mkdirSync(logs, { recursive: true })

const args = process.argv.slice(2)
const jobs = args.includes('--jobs') ? Number(args[args.indexOf('--jobs') + 1]) : 1
const named = args.filter((a, i) => !a.startsWith('--') && args[i - 1] !== '--jobs')

// Suite name → its file, for this folder and the checks above it.
const files = Object.fromEntries(
  [here, dirname(here)].flatMap(dir =>
    readdirSync(dir)
      .filter(f => f.endsWith('.mjs') && f !== 'run.mjs' && !f.startsWith('_'))
      .map(f => [basename(f, '.mjs'), join(dir, f)]),
  ),
)
const all = Object.keys(files).sort()
const suites = named.length ? named : all

const unknown = suites.filter(s => !all.includes(s))
if (unknown.length) {
  console.error(`no such suite: ${unknown.join(', ')} (have: ${all.join(', ')})`)
  process.exit(1)
}

const runSuite = name =>
  new Promise(done => {
    const started = Date.now()
    const child = spawn('node', [drive, files[name]], {
      stdio: ['ignore', 'pipe', 'pipe'],
    })
    let out = ''
    child.stdout.on('data', d => (out += d))
    child.stderr.on('data', d => (out += d))
    child.on('close', code => {
      const total = out.match(/all (\d+) assertions passed/)
      const ok = code === 0 && !!total
      // drive.mjs says so when a failure is the app not loading, not a result.
      const churn = !ok && /The app failed to load/.test(out)
      writeFileSync(join(logs, `${name}.log`), out)
      done({
        name,
        ok,
        churn,
        out,
        seconds: Math.round((Date.now() - started) / 1000),
        total: total?.[1],
      })
    })
  })

const pool = async (items, size, fn) => {
  const results = []
  const queue = [...items]
  const worker = async () => {
    while (queue.length) results.push(await fn(queue.shift()))
  }
  await Promise.all(Array.from({ length: Math.min(size, items.length) }, worker))
  return results
}

const started = Date.now()
const first = await pool(suites, jobs, async name => {
  const r = await runSuite(name)
  console.log(
    `${r.ok ? 'pass' : r.churn ? 'LOAD' : 'FAIL'}  ${name} (${r.seconds}s${r.total ? `, ${r.total} assertions` : ''})`,
  )
  return r
})

const retried = []
for (const r of first.filter(r => !r.ok)) {
  writeFileSync(join(logs, `${r.name}.first.log`), r.out)
  const again = await runSuite(r.name)
  console.log(`${again.ok ? 'pass' : 'FAIL'}  ${r.name} on retry (${again.seconds}s)`)
  retried.push({ first: r, again })
}

const failed = retried.filter(r => !r.again.ok)
for (const { first: r, again } of retried) {
  if (again.ok && r.churn) continue
  if (again.ok)
    console.log(`flaky: ${r.name} failed once, passed on retry; log ${logs}/${r.name}.first.log`)
  else console.log(`${r.name} failed twice; logs ${logs}/${r.name}.first.log and ${r.name}.log`)
}

console.log(
  `\n${suites.length - failed.length}/${suites.length} suites passed in ${Math.round((Date.now() - started) / 1000)}s` +
    (retried.length ? ` (${retried.length - failed.length} only on retry)` : ''),
)
process.exitCode = failed.length ? 1 : 0
