import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'

// The product is called @Human, in every tracked file: interface text, emails,
// docs, prompts, comments and dev notes. In a webapp message the @ is vue-i18n
// syntax and is written {'@'}, so the second test compiles every message the
// way vue-i18n will, which also holds the other literals vue-i18n reserves
// ({, }, |, and the @ of an address such as user@host).

const here = dirname(fileURLToPath(import.meta.url))
const root = join(here, '../../../..')

// vue-i18n's own compiler, reached through vue-i18n so it is the same version.
const fromVueI18n = createRequire(createRequire(import.meta.url).resolve('vue-i18n'))
const { baseCompile } = createRequire(fromVueI18n.resolve('@intlify/core-base'))(
  '@intlify/message-compiler',
)

const BARE = /(?<![@\w}])Human(?!\w)/g
// The @ split by an empty HTML comment: GitHub renders it without linking
// the user named Human.
const MENTION_PROOF = '@<!-- -->'

// The exceptions, shared with dev_commit_create's check: words that make
// "Human" a person, files where "Human:" is a prompt's role label, and what is
// not ours to rename.
const rules = JSON.parse(readFileSync(join(root, 'dev/mcp/tools/brand-name.json'), 'utf8'))
const escape = w => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
const PERSON = new RegExp(
  `^(${rules.person.map(w => (w.startsWith('-') ? escape(w) : `\\s+${escape(w)}`)).join('|')})`,
)
const ROLE_LABEL = new Set(rules.roleLabelFiles)
const skipped = f =>
  rules.checkerFiles.includes(f) ||
  rules.skippedRoots.some(r => f.startsWith(r)) ||
  f.split('/').some(seg => rules.skippedSegments.includes(seg))

function bareMentions(file, text) {
  const found = []
  text.split('\n').forEach((line, i) => {
    for (const m of line.matchAll(BARE)) {
      const before = line.slice(0, m.index)
      const after = line.slice(m.index + m[0].length)
      if (before.endsWith(MENTION_PROOF)) continue
      if (PERSON.test(after)) continue
      if (/[/~]$/.test(before) && after.startsWith('/')) continue // a directory on disk
      if (ROLE_LABEL.has(file) && (after.startsWith(':') || before.endsWith('|'))) continue
      found.push(`${file}:${i + 1}: ${line.trim().slice(0, 120)}`)
    }
  })
  return found
}

function messages(node, path = '', out = []) {
  if (typeof node === 'string') out.push([path, node])
  else if (node && typeof node === 'object') {
    for (const [k, v] of Object.entries(node)) messages(v, path ? `${path}.${k}` : k, out)
  }
  return out
}

describe('the product name', () => {
  it('is written @Human in every tracked file', () => {
    const files = execFileSync('git', ['ls-files', '-z'], {
      cwd: root,
      encoding: 'utf8',
      maxBuffer: 1e8,
    })
      .split('\0')
      .filter(f => f && !skipped(f))

    const found = []
    for (const file of files) {
      let text
      try {
        text = readFileSync(join(root, file), 'utf8')
      } catch {
        continue
      }
      if (text.includes('\0') || !text.includes('Human')) continue
      found.push(...bareMentions(file, text))
    }

    expect(found).toEqual([])
  }, 60_000)

  it("compiles in every webapp message, @ written {'@'}", () => {
    const dir = join(root, 'locale/en/human-webapp')
    const files = execFileSync('git', ['ls-files', '*.yaml'], { cwd: dir, encoding: 'utf8' })
      .split('\n')
      .filter(Boolean)

    const broken = []
    for (const file of files) {
      for (const [key, message] of messages(yaml.load(readFileSync(join(dir, file), 'utf8')))) {
        const errors = []
        baseCompile(message, { onError: e => errors.push(e.message) })
        if (errors.length) broken.push(`${file} ${key}: ${errors[0]} — ${message.slice(0, 80)}`)
      }
    }

    expect(broken).toEqual([])
  })
})
