import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'

// TAQ text wraps rather than ending in an ellipsis, the canvas nodes included:
// the layout spaces them by their rendered height.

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

  it('truncates nothing', () => {
    const offenders = sources.filter(s => truncated(s.text).length).map(s => s.path)
    expect(offenders).toEqual([])
  })
})
