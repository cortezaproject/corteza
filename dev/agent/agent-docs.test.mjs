// Tests that hold the agent rule files to each other and to the repo:
//
//   node --test dev/agent/agent-docs.test.mjs
//
// The rule files are AGENTS.md, CLAUDE.md, .claude/reporting.md, every skill
// and dev/agent/README.md. They point at each other and name scripts, skills
// and tools; a pointer to nothing, or a rule kept in one file after another
// file replaced it, reads as a rule and is followed.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..')
const SKILLS_DIR = join(ROOT, '.claude', 'skills')

const skills = readdirSync(SKILLS_DIR, { withFileTypes: true })
  .filter(d => d.isDirectory() && existsSync(join(SKILLS_DIR, d.name, 'SKILL.md')))
  .map(d => d.name)

const RULE_FILES = [
  'AGENTS.md',
  'CLAUDE.md',
  '.claude/reporting.md',
  'dev/agent/README.md',
  ...skills.map(s => `.claude/skills/${s}/SKILL.md`),
]

const read = rel => readFileSync(join(ROOT, rel), 'utf8')
const texts = Object.fromEntries(RULE_FILES.map(f => [f, read(f)]))

// One line per paragraph, so a phrase or a pointer wrapped across lines is
// still found.
const flat = s => s.replace(/\s+/g, ' ')

// anchors(text) — what a "§ name" may point at: a heading, or the bold
// lead-in that names a rule.
function anchors(text) {
  const found = []
  for (const m of text.matchAll(/^#+\s+(.+)$/gm)) found.push(m[1].trim())
  for (const m of text.matchAll(/\*\*([^*]+)\*\*/g)) found.push(flat(m[1]).trim())
  return found.map(a => a.toLowerCase())
}

const POINTER_TARGETS = {
  'AGENTS.md': 'AGENTS.md',
  'CLAUDE.md': 'CLAUDE.md',
  'reporting.md': '.claude/reporting.md',
}

// pointers(text) — every "<file> § <name>" in a rule file, with the text that
// follows the sign.
function pointers(text) {
  const out = []
  const re = /(AGENTS\.md|CLAUDE\.md|reporting\.md)`?\s*§\s*([^§]{1,80})/g
  for (const m of flat(text).matchAll(re)) out.push({ file: m[1], rest: m[2] })
  return out
}

test('every § pointer names a heading or a rule that exists', () => {
  const dangling = []
  for (const [from, text] of Object.entries(texts)) {
    for (const { file, rest } of pointers(text)) {
      const known = anchors(texts[POINTER_TARGETS[file]])
      const want = rest.toLowerCase()
      if (!known.some(a => want.startsWith(a))) {
        dangling.push(`${from}: ${file} § ${rest.slice(0, 40).trim()}`)
      }
    }
  }
  assert.deepEqual(dangling, [])
})

test('CLAUDE.md lists exactly the skills that exist', () => {
  const listed = [...texts['CLAUDE.md'].matchAll(/`\/([a-z][a-z-]*)`/g)].map(m => m[1])
  assert.deepEqual([...new Set(listed)].sort(), [...skills].sort())
})

test('every dev/agent script a rule file names is on disk', () => {
  const missing = []
  for (const [from, text] of Object.entries(texts)) {
    for (const m of text.matchAll(/`(dev\/agent\/[A-Za-z0-9_.\/-]+\.(?:sh|mjs|py))[ `]/g)) {
      // A path with a placeholder segment names a shape, not a file.
      if (m[1].includes('<')) continue
      if (!existsSync(join(ROOT, m[1]))) missing.push(`${from}: ${m[1]}`)
    }
  }
  assert.deepEqual(missing, [])
})

// The names the dev MCP server registers its tools under.
function registeredTools() {
  const dir = join(ROOT, 'dev', 'mcp', 'tools')
  const names = new Set()
  for (const f of readdirSync(dir)) {
    if (!f.endsWith('.go') || f.endsWith('_test.go')) continue
    const src = readFileSync(join(dir, f), 'utf8')
    for (const m of src.matchAll(/NewTool\(\s*"(dev_[a-z_]+)"/g)) names.add(m[1])
  }
  return names
}

test('every dev_ tool a rule file names is registered', () => {
  const tools = registeredTools()
  assert.ok(tools.size > 0, 'no tools found under dev/mcp/tools')
  const unknown = []
  for (const [from, text] of Object.entries(texts)) {
    // A tool is `dev_<area>_<verb>`. A name ending in "_" is a family
    // (`dev_intent_*`), held by its prefix.
    for (const m of text.matchAll(/`(dev_[a-z]+_[a-z_]*)\*?`/g)) {
      const name = m[1]
      const ok = name.endsWith('_') ? [...tools].some(t => t.startsWith(name)) : tools.has(name)
      if (!ok) unknown.push(`${from}: ${name}`)
    }
  }
  assert.deepEqual(unknown, [])
})

// Wording of rules that were replaced. A rule restated in a second file
// outlives the change to the first; each entry names the rule that holds.
const RETIRED = [
  { phrase: /yes to visuals/i, holds: 'AGENTS.md: a UX change is always drawn, never asked about' },
  { phrase: /text mockup per/i, holds: 'AGENTS.md: never a text or ASCII mockup' },
  { phrase: /is a text mockup/i, holds: 'AGENTS.md: never a text or ASCII mockup' },
  { phrase: /grade decides whether/i, holds: "reporting.md: landing is the agent's call" },
  { phrase: /lands? unasked/i, holds: "reporting.md: landing is the agent's call" },
  { phrase: /High-confidence change/i, holds: "reporting.md: landing is the agent's call" },
]

test('retired wording is in no rule file', () => {
  const back = []
  for (const [from, text] of Object.entries(texts)) {
    const one = flat(text)
    for (const { phrase, holds } of RETIRED) {
      if (phrase.test(one)) back.push(`${from}: ${phrase} — ${holds}`)
    }
  }
  assert.deepEqual(back, [])
})

test('"once per session" is said of the demo screenshot only', () => {
  const stray = []
  for (const [from, text] of Object.entries(texts)) {
    // Sentence by sentence: the question asked once is the demo screenshot's.
    for (const sentence of flat(text).split(/(?<=[.:;])\s/)) {
      if (/once per session/i.test(sentence) && !/demo screenshot/i.test(sentence)) {
        stray.push(`${from}: ${sentence.slice(0, 90)}`)
      }
    }
  }
  assert.deepEqual(stray, [])
})
