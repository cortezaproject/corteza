import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// Undo brings back steps the model no longer lists, so a new step's ID is
// minted above those too: two steps sharing an ID would collide on save.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: vi.fn(), currentRoute: { value: { params: { id: '7' } } } }),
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

const taq = (automationID: string) => ({
  automationID,
  enabled: true,
  meta: { short: `TAQ ${automationID}` },
  triggers: [
    {
      triggerID: '1',
      handle: 'trigger_1',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'onManual',
      meta: { short: 'Manual' },
    },
  ],
  steps: [
    { stepID: '2', handle: 'step_2', kind: 'function', ref: 'fnA', arguments: [] },
    { stepID: '3', handle: 'step_3', kind: 'function', ref: 'fnB', arguments: [] },
  ],
  paths: [
    { parentID: '1', childID: '2' },
    { parentID: '2', childID: '3' },
  ],
})

function editorWith(read: (id: string) => Promise<unknown>) {
  const automationAPI = {
    ngAutomationRead: vi.fn(({ automationID }: { automationID: string }) => read(automationID)),
    ngAutomationCreate: vi.fn(async (d: unknown) => d),
    ngAutomationUpdate: vi.fn(async (d: unknown) => d),
  }
  let editor!: ReturnType<typeof useFlowEditor>
  mount(
    defineComponent({
      setup() {
        editor = useFlowEditor()
        return () => null
      },
    }),
    { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: {}, $toast: null } } },
  )
  return { editor, automationAPI }
}

describe('useFlowEditor step IDs', () => {
  it('mints a new step ID above a step that undo brought back', async () => {
    const { editor } = editorWith(async id => taq(id))
    await editor.load('101')
    await flushPromises()
    const stepIDs = () => editor.nodes.value.map(n => n.data?.stepID).filter(Boolean)

    const last = editor.nodes.value.find(n => n.data?.stepID === '3')!
    editor.deleteNode(last)
    await flushPromises()
    editor.undo()
    await flushPromises()
    expect(stepIDs()).toContain('3')

    const second = editor.nodes.value.find(n => n.data?.stepID === '2')!
    const out = editor.edges.value.find(e => e.source === second.id)!
    editor.addNode({ id: 'fnC', type: 'function', ref: 'fnC', label: 'C' } as never, {
      edgeId: out.id,
      source: out.source,
      target: out.target,
    })
    await flushPromises()

    const ids = stepIDs()
    expect(new Set(ids).size, ids.join(',')).toBe(ids.length)
  })

  it('keeps the handles a trigger and a step were saved with', async () => {
    const named = (id: string) => {
      const t = taq(id)
      t.triggers[0].handle = 'ask'
      t.steps[0].handle = 'lookup'
      return t
    }
    const { editor, automationAPI } = editorWith(async id => named(id))
    await editor.load('101')
    await flushPromises()
    await editor.save()
    await flushPromises()

    const sent = automationAPI.ngAutomationUpdate.mock.calls.at(-1)![0] as any
    expect(sent.triggers.map((t: any) => t.handle)).toEqual(['ask'])
    const steps = sent.steps.map((s: any) => s.handle)
    expect(steps).toContain('lookup')
    expect(steps).not.toContain('step_2')
  })
})
