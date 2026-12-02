import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A TAQ of a project version that is no longer a draft can be looked at and
// run, never changed: every edit the builder offers is refused by the editor
// itself, so nothing it shows can drift from what is stored.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: vi.fn(), currentRoute: { value: { params: {} } } }),
}))

const store = {
  functions: [],
  triggers: [],
  updateInList: () => {},
  ensureCatalog: vi.fn(async () => {}),
}
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

import { useFlowEditor } from './useFlowEditor'

const TAQ = {
  automationID: '7',
  projectID: '100',
  enabled: true,
  meta: { short: 'Published' },
  triggers: [
    {
      triggerID: '1',
      handle: 'trigger_1',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'onManual',
    },
  ],
  steps: [{ stepID: '2', handle: 'step_2', kind: 'function', ref: 'fnA', arguments: [] }],
  paths: [{ parentID: '1', childID: '2' }],
}

async function loaded(status: string, flags: Record<string, boolean> = {}) {
  const automationAPI = { ngAutomationRead: vi.fn(async () => ({ ...TAQ, ...flags })) }
  const systemAPI = { projectRead: vi.fn(async () => ({ projectID: '100', status })) }
  let editor!: ReturnType<typeof useFlowEditor>
  mount(
    defineComponent({
      setup() {
        editor = useFlowEditor()
        return () => null
      },
    }),
    { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: systemAPI, $toast: null } } },
  )
  await editor.load('7')
  await flushPromises()
  return editor
}

function snapshot(editor: ReturnType<typeof useFlowEditor>) {
  return JSON.stringify({
    nodes: editor.nodes.value.map(n => [n.id, n.data]),
    edges: editor.edges.value.map(e => e.id),
    automation: editor.automation.value,
  })
}

describe('useFlowEditor read-only', () => {
  it('refuses every edit while the project version is not a draft', async () => {
    const editor = await loaded('published')
    expect(editor.readOnly.value).toBe(true)
    const before = snapshot(editor)
    const step = editor.nodes.value.find(n => n.data?.stepID === '2')!
    const edge = editor.edges.value[0]

    expect(
      editor.addNode({ id: 'fnB', type: 'function', ref: 'fnB', label: 'B' } as never, {
        edgeId: edge.id,
        source: edge.source,
        target: edge.target,
      }),
    ).toBeNull()
    editor.deleteNode(step)
    editor.replaceNode(step.id, { id: 'fnC', type: 'function', ref: 'fnC', label: 'C' } as never)
    editor.updateNodeData(step.id, { label: 'Renamed' })
    editor.updateEdgeCondition(edge.id, { ref: 'eq', args: [] })
    editor.updateSettings({ enabled: false })
    editor.undo()
    await flushPromises()

    expect(snapshot(editor)).toBe(before)
    expect(editor.isDirty.value).toBe(false)
  })

  it('still edits a TAQ of a draft version', async () => {
    const editor = await loaded('draft')
    expect(editor.readOnly.value).toBe(false)
    editor.updateSettings({ enabled: false })
    expect(editor.isDirty.value).toBe(true)
  })

  it('refuses every edit on a draft when the server says the person may not change the TAQ', async () => {
    const editor = await loaded('draft', {
      canUpdateNgAutomation: false,
      canExecuteNgAutomation: true,
    })
    expect(editor.locked.value).toBe(false)
    expect(editor.readOnly.value).toBe(true)
    expect(editor.mayRun.value).toBe(true)
    editor.updateSettings({ enabled: false })
    expect(editor.isDirty.value).toBe(false)
  })

  it('takes the right to run away only when the server says so', async () => {
    expect((await loaded('draft', { canExecuteNgAutomation: false })).mayRun.value).toBe(false)
    expect((await loaded('draft', { canUpdateNgAutomation: true })).mayRun.value).toBe(true)
  })
})
