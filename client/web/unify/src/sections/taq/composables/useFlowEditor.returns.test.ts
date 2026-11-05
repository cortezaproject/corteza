import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// What an End step returns is its arguments: they load onto the End node and
// are saved with the termination step, so a reload shows them again.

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

const returns = [
  { argumentName: 'returns', target: 'found', type: 'Boolean', value: 'true' },
  { argumentName: 'returns', target: 'code', type: 'Any', scope: 'trigger_1', expr: 'code' },
]

const taq = {
  automationID: '7',
  enabled: true,
  meta: { short: 'Find client' },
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
    { stepID: '2', handle: 'step_2', kind: 'termination', ref: 'termination', arguments: returns },
  ],
  paths: [{ parentID: '1', childID: '2' }],
}

async function loaded() {
  const automationAPI = {
    ngAutomationRead: vi.fn(async () => JSON.parse(JSON.stringify(taq))),
    ngAutomationCreate: vi.fn(async (d: unknown) => d),
    ngAutomationUpdate: vi.fn(async (d: Record<string, unknown>) => d),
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
  await editor.load('7')
  await flushPromises()
  return { editor, automationAPI }
}

const endNode = (editor: ReturnType<typeof useFlowEditor>) =>
  editor.nodes.value.find(n => n.type === 'end')!

describe('useFlowEditor End returns', () => {
  it('loads what the End returns onto its node', async () => {
    const { editor } = await loaded()
    expect(endNode(editor).data.arguments).toEqual(returns)
  })

  it('saves edited returns with the termination step', async () => {
    const { editor, automationAPI } = await loaded()
    const next = [{ argumentName: 'returns', target: 'found', type: 'Boolean', value: 'false' }]

    editor.updateNodeData(endNode(editor).id, { arguments: next })
    await editor.save()

    const saved = automationAPI.ngAutomationUpdate.mock.calls[0][0] as any
    const end = saved.steps.find((s: any) => s.kind === 'termination')
    expect(end.arguments).toEqual([expect.objectContaining(next[0])])
  })
})
