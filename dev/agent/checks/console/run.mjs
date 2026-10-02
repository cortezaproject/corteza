#!/usr/bin/env node
// Runs the console browser suites in parallel against this checkout's stack.
// Each suite makes its own throwaway project, so suites share no data; a
// suite that fails is run once more on its own, and only a second failure
// counts.
//
// Run: node dev/agent/checks/console/run.mjs                  every suite
//      node dev/agent/checks/console/run.mjs agents pages     just these
//      node dev/agent/checks/console/run.mjs --jobs 2         fewer at once
import { spawn } from 'node:child_process'
import { mkdirSync, readdirSync, writeFileSync } from 'node:fs'
import { basename, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const drive = join(here, '..', '..', 'drive.mjs')
const logs = join(here, '..', '..', '.state', 'console-checks', 'logs')
mkdirSync(logs, { recursive: true })

const args = process.argv.slice(2)
const jobs = args.includes('--jobs') ? Number(args[args.indexOf('--jobs') + 1]) : 3
const named = args.filter((a, i) => !a.startsWith('--') && args[i - 1] !== '--jobs')

const all = readdirSync(here)
  .filter(f => f.endsWith('.mjs') && f !== 'run.mjs')
  .map(f => basename(f, '.mjs'))
  .sort()
const suites = named.length ? named : all

const unknown = suites.filter(s => !all.includes(s))
if (unknown.length) {
  console.error(`no such suite: ${unknown.join(', ')} (have: ${all.join(', ')})`)
  process.exit(1)
}

const runSuite = name =>
  new Promise(done => {
    const started = Date.now()
    const child = spawn('node', [drive, join(here, `${name}.mjs`)], {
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
  console.log(`${again.ok ? 'pass' : 'FAIL'}  ${r.name} on its own (${again.seconds}s)`)
  retried.push({ first: r, again })
}

const failed = retried.filter(r => !r.again.ok)
for (const { first: r, again } of retried) {
  if (again.ok && r.churn) continue
  if (again.ok)
    console.log(
      `flaky: ${r.name} failed in parallel, passed alone; log ${logs}/${r.name}.first.log`,
    )
  else console.log(`${r.name} failed twice; logs ${logs}/${r.name}.first.log and ${r.name}.log`)
}

console.log(
  `\n${suites.length - failed.length}/${suites.length} suites passed in ${Math.round((Date.now() - started) / 1000)}s` +
    (retried.length ? ` (${retried.length - failed.length} only on retry)` : ''),
)
process.exitCode = failed.length ? 1 : 0
