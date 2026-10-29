import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'
import yaml from 'js-yaml'

// A toggle card's description is one sentence of at most 100 characters in the
// English bundle; anything longer goes in its hint (input.intent.md).

const SRC = dirname(fileURLToPath(import.meta.url))
const LOCALE = join(SRC, '../../../../locale/en/human-webapp')
const LIMIT = 100

const bundle = new Map()
for (const f of readdirSync(LOCALE).filter(f => f.endsWith('.yaml'))) {
  const flatten = (node, path) => {
    if (node && typeof node === 'object') {
      for (const [k, v] of Object.entries(node)) flatten(v, [...path, k])
    } else {
      bundle.set(path.join('.'), String(node))
    }
  }
  flatten(yaml.load(readFileSync(join(LOCALE, f), 'utf8')) || {}, [f.slice(0, -5)])
}

const vueFiles = []
const walk = dir => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path)
    else if (name.endsWith('.vue')) vueFiles.push(path)
  }
}
walk(SRC)

// The opening tag from `start`, reading past a `>` inside a quoted attribute.
function openingTag(source, start) {
  let quote = null
  for (let i = start; i < source.length; i++) {
    const c = source[i]
    if (quote) {
      if (c === quote) quote = null
    } else if (c === '"' || c === "'") {
      quote = c
    } else if (c === '>') {
      return source.slice(start, i + 1)
    }
  }
  return source.slice(start)
}

const descriptions = []
for (const file of vueFiles) {
  const source = readFileSync(file, 'utf8')
  let at = source.indexOf('<CInputToggleCard')
  while (at !== -1) {
    const key = openingTag(source, at).match(/:description="\s*\$?t\(\s*'([^']+)'/)?.[1]
    if (key) descriptions.push({ where: relative(SRC, file), key, text: bundle.get(key) })
    at = source.indexOf('<CInputToggleCard', at + 1)
  }
}

describe('toggle card descriptions', () => {
  it('finds the cards it checks', () => {
    expect(descriptions.length).toBeGreaterThan(50)
  })

  it('names a key the English bundle has', () => {
    expect(descriptions.filter(d => d.text === undefined).map(d => d.key)).toEqual([])
  })

  it(`keeps each to ${LIMIT} characters`, () => {
    const long = descriptions
      .filter(d => d.text && d.text.length > LIMIT)
      .map(d => `${d.where}: ${d.key} (${d.text.length})`)
    expect(long).toEqual([])
  })
})
