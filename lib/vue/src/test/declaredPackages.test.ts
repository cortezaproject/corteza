import { readdirSync, readFileSync } from 'fs'
import { join } from 'path'
import { describe, expect, it } from 'vitest'

const root = join(__dirname, '..', '..')
const manifest = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8'))

const runtime = new Set([
  ...Object.keys(manifest.dependencies),
  ...Object.keys(manifest.peerDependencies),
])
const all = new Set([...runtime, ...Object.keys(manifest.devDependencies)])

const isTest = (file: string) =>
  /\.test\.ts$/.test(file) || file.includes(join('src', 'test') + '/')

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap(entry => {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) return entry.name === 'node_modules' ? [] : sources(full)
    return /\.(ts|js|vue)$/.test(entry.name) ? [full] : []
  })
}

// The package a specifier names: `primevue/button` is `primevue`,
// `@codemirror/state/x` is `@codemirror/state`. Relative paths, aliases and
// Node's own modules name none.
function packageOf(specifier: string): string | null {
  if (/^[./~]|^@\/|^node:|^virtual:/.test(specifier)) return null
  if (['fs', 'path', 'url', 'child_process'].includes(specifier)) return null
  const parts = specifier.split('/')
  return specifier.startsWith('@') ? parts.slice(0, 2).join('/') : parts[0]
}

const IMPORT = /(?:\bfrom\s+|\bimport\s*\(\s*|\bimport\s+|\brequire\(\s*)['"]([^'"\n]+)['"]/g

describe('packages the library imports', () => {
  it('are all declared in its package.json', () => {
    const undeclared = new Set<string>()

    for (const file of sources(join(root, 'src'))) {
      const allowed = isTest(file) ? all : runtime
      for (const [, specifier] of readFileSync(file, 'utf8').matchAll(IMPORT)) {
        const name = packageOf(specifier)
        if (name && !allowed.has(name)) undeclared.add(`${name} (${file.slice(root.length + 1)})`)
      }
    }

    expect([...undeclared].sort()).toEqual([])
  })
})
