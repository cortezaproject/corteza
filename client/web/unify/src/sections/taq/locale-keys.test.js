import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'
import yaml from 'js-yaml'
import { STRUCT_FIELDS } from './utils/struct-fields'

// Every translation key the TAQ section names literally exists in the English
// bundle, so no screen falls back to the inline default or the raw key.

const TAQ = dirname(fileURLToPath(import.meta.url))
const LOCALE = join(TAQ, '../../../../../../locale/en/human-webapp')

const bundle = new Set()
for (const f of readdirSync(LOCALE).filter(f => f.endsWith('.yaml'))) {
  const flatten = (node, path) => {
    if (node && typeof node === 'object') {
      for (const [k, v] of Object.entries(node)) flatten(v, [...path, k])
    } else {
      bundle.add(path.join('.'))
    }
  }
  flatten(yaml.load(readFileSync(join(LOCALE, f), 'utf8')) || {}, [f.slice(0, -5)])
}

const sources = []
const walk = dir => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path)
    else if (/\.(vue|ts|js)$/.test(name) && !/\.test\.|\.spec\./.test(name)) sources.push(path)
  }
}
walk(TAQ)

// t('a.b'), $t("a.b", ...), i18n.t('a.b') — a quoted key closed before an
// argument separator; concatenated or templated keys are not literal.
const KEY = /(?<![\w$])\$?t\(\s*(['"])([a-zA-Z][\w-]*(?:\.[\w-]+)+)\1\s*[,)]/g

const used = new Map()
for (const path of sources) {
  for (const [, , key] of readFileSync(path, 'utf8').matchAll(KEY)) {
    if (!used.has(key)) used.set(key, new Set())
    used.get(key).add(relative(TAQ, path))
  }
}

describe('TAQ translation keys', () => {
  it('finds the keys the section uses, so the sweep below means something', () => {
    expect(used.size).toBeGreaterThan(200)
  })

  it('names only keys that exist in the English bundle', () => {
    const missing = [...used]
      .filter(([key]) => !bundle.has(key))
      .map(([key, files]) => `${key} ← ${[...files].join(', ')}`)
    expect(missing).toEqual([])
  })

  it('names every struct property a step result offers', () => {
    const missing = Object.values(STRUCT_FIELDS)
      .flat()
      .map(f => `builder.referencePanel.fields.${f.name}`)
      .filter(key => !bundle.has(key))
    expect(missing).toEqual([])
  })
})
