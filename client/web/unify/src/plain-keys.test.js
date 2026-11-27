import { describe, it, expect } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join, dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

// A resource's key ("corteza::system:user/1") is for the API. A screen prints
// it through plainKeys, and no message a person reads holds the prefix.

const here = dirname(fileURLToPath(import.meta.url))
const root = join(here, '../../../..')

const files = (dir, ext, out = []) => {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    if (e.name === 'node_modules' || e.name === 'dist') continue
    const p = join(dir, e.name)
    if (e.isDirectory()) files(p, ext, out)
    else if (e.name.endsWith(ext)) out.push(p)
  }
  return out
}

const lines = (paths, test) =>
  paths.flatMap(p =>
    readFileSync(p, 'utf8')
      .split('\n')
      .map((line, i) => (test(line) ? `${relative(root, p)}:${i + 1}: ${line.trim()}` : ''))
      .filter(Boolean),
  )

// A template printing a key as the server sent it.
const RAW_KEY = /\{\{\s*[\w.?]+\.(resource|resourceType)\s*\}\}/

describe('resource keys on screen', () => {
  it('no template prints a resource or a trigger key as stored', () => {
    const vue = [
      ...files(join(root, 'client/web/unify/src'), '.vue'),
      ...files(join(root, 'lib/vue/src'), '.vue'),
    ]
    expect(lines(vue, l => RAW_KEY.test(l))).toEqual([])
  })

  it('no message names the key prefix', () => {
    const yaml = files(join(root, 'locale/en'), '.yaml')
    expect(lines(yaml, l => /corteza/i.test(l))).toEqual([])
  })
})
