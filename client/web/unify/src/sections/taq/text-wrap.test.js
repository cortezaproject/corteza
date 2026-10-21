import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'

// TAQ text wraps rather than ending in an ellipsis. The canvas nodes are the
// exception: they have a fixed size, so a cut-off line there carries its full
// text as a tooltip.

const TAQ = dirname(fileURLToPath(import.meta.url))
const NODES = ['StepNode.vue', 'TriggerNode.vue', 'BranchNode.vue', 'IteratorNode.vue']

const sources = []
const walk = dir => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path)
    else if (name.endsWith('.vue'))
      sources.push({ name, path: relative(TAQ, path), text: readFileSync(path, 'utf8') })
  }
}
walk(TAQ)

// The opening tags whose class list holds `truncate`.
const truncated = text =>
  [...text.matchAll(/<[a-zA-Z][^>]*\bclass="[^"]*\btruncate\b[^"]*"[^>]*>/g)].map(m => m[0])

describe('TAQ text wrapping', () => {
  it('finds the canvas nodes, so the checks below mean something', () => {
    expect(sources.filter(s => NODES.includes(s.name))).toHaveLength(NODES.length)
  })

  it('truncates nothing outside the canvas nodes', () => {
    const offenders = sources
      .filter(s => !NODES.includes(s.name))
      .filter(s => truncated(s.text).length)
      .map(s => s.path)
    expect(offenders).toEqual([])
  })

  it.each(NODES)('%s gives every cut-off line its full text as a tooltip', name => {
    const tags = truncated(sources.find(s => s.name === name).text)
    expect(tags.length).toBeGreaterThan(0)
    for (const tag of tags) expect(tag).toMatch(/:title="/)
  })
})
