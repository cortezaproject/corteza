import { expect } from 'chai'
import { existsSync, readFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'

// Everything the package entry imports statically ships in the webapp's
// entry chunk. Packages that only some screens need are imported on demand
// (import()), and this test walks the static graph to keep it that way.

const ON_DEMAND = ['moment']

const STATIC_IMPORT = /^\s*(?:import|export)\s+(?!type\b)(?:[^'";]*?\sfrom\s+)?['"]([^'"]+)['"]/gm

function resolveLocal(from: string, spec: string): string | null {
  const base = resolve(dirname(from), spec)
  for (const candidate of [
    base,
    `${base}.ts`,
    `${base}.js`,
    join(base, 'index.ts'),
    join(base, 'index.js'),
  ]) {
    if (existsSync(candidate) && candidate.match(/\.(ts|js)$/)) return candidate
  }
  return null
}

// Every package reached from the entry by static imports, with the file
// that imports it.
function staticPackages(entry: string): Map<string, string> {
  const packages = new Map<string, string>()
  const seen = new Set<string>()
  const queue = [entry]
  while (queue.length) {
    const file = queue.pop() as string
    if (seen.has(file)) continue
    seen.add(file)
    const source = readFileSync(file, 'utf8')
    for (const [, spec] of source.matchAll(STATIC_IMPORT)) {
      if (spec.startsWith('.')) {
        const local = resolveLocal(file, spec)
        if (local) queue.push(local)
      } else {
        const name = spec.startsWith('@')
          ? spec.split('/').slice(0, 2).join('/')
          : spec.split('/')[0]
        if (!packages.has(name)) packages.set(name, file)
      }
    }
  }
  return packages
}

describe('boot imports', () => {
  const entry = resolve(__dirname, 'index.ts')

  it('reaches the package graph it walks', () => {
    const packages = staticPackages(entry)
    expect(packages.has('axios'), 'axios is imported statically by the API clients').to.equal(true)
  })

  for (const name of ON_DEMAND) {
    it(`does not import ${name} statically`, () => {
      const packages = staticPackages(entry)
      expect(packages.get(name), `${name} is imported statically`).to.equal(undefined)
    })
  }
})
