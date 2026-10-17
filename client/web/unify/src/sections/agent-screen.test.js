import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

// Every editor of something the Assistant can work on tells it what is open.
// A screen left out sends only its route, and "this" means nothing.
const EDITORS = [
  ['taq/views/Builder.vue', 'taq'],
  ['workflow/views/Editor.vue', 'workflow'],
  ['agentic/views/Editor.vue', 'agent'],
  ['chatbot/views/Editor.vue', 'chatbot'],
  ['project/views/ProjectShell.vue', 'project'],
  ['admin/views/system/User/Editor.vue', 'user'],
  ['admin/views/system/Role/Editor.vue', 'role'],
]

describe('screens describe themselves to the Assistant', () => {
  for (const [file, kind] of EDITORS) {
    it(`${file} registers a ${kind}`, () => {
      const src = readFileSync(resolve(__dirname, file), 'utf8')
      expect(src).toMatch(/useAgentScreen\(/)
      expect(src).toContain(`kind: '${kind}'`)
    })
  }

  it('the shell sends what they describe with each question', () => {
    const app = readFileSync(resolve(__dirname, '../App.vue'), 'utf8')
    expect(app).toMatch(/const open = agentScreen\(\)/)
    expect(app).toMatch(/ctx\.screen = \{ title: document\.title/)
  })
})
