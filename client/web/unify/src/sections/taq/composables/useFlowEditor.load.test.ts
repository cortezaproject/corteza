import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// The builder keeps one editor while it moves between TAQs: only the TAQ asked
// for last is shown, and one that cannot be read leaves nothing to edit or save.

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

describe('useFlowEditor load', () => {
  it('shows the TAQ asked for last when an earlier load answers after it', async () => {
    let answerFirst!: () => void
    const { editor } = editorWith(id =>
      id === '101'
        ? new Promise(resolve => (answerFirst = () => resolve(taq('101'))))
        : Promise.resolve(taq('102')),
    )

    const first = editor.load('101')
    await editor.load('102')
    answerFirst()
    await first
    await flushPromises()

    expect(editor.automationId.value).toBe('102')
    expect(editor.loading.value).toBe(false)
  })

  it('leaves nothing to edit or save when the TAQ cannot be read', async () => {
    const { editor, automationAPI } = editorWith(async id =>
      id === '101' ? taq('101') : Promise.reject(new Error('This TAQ does not exist')),
    )
    await editor.load('101')
    await flushPromises()
    expect(editor.nodes.value.length).toBeGreaterThan(0)

    await editor.load('404')
    await flushPromises()

    expect(editor.loadError.value).toBe('This TAQ does not exist')
    expect(editor.automationId.value).toBe('0')
    expect(editor.nodes.value).toEqual([])
    expect(editor.isDirty.value).toBe(false)

    await editor.save()
    expect(automationAPI.ngAutomationCreate).not.toHaveBeenCalled()
    expect(automationAPI.ngAutomationUpdate).not.toHaveBeenCalled()
  })

  it('clears the load error when the next TAQ loads', async () => {
    const { editor } = editorWith(async id =>
      id === '101' ? taq('101') : Promise.reject(new Error('gone')),
    )
    await editor.load('404')
    await editor.load('101')
    await flushPromises()

    expect(editor.loadError.value).toBe('')
    expect(editor.automationId.value).toBe('101')
  })

  it("drops the previous TAQ's run trace when another TAQ loads", async () => {
    const { editor } = editorWith(async id => taq(id))
    await editor.load('101')
    editor.traceStatus.value = 'failed'
    editor.traceFrames.value = [{ stepID: '2' } as never]

    await editor.load('102')
    await flushPromises()

    expect(editor.traceStatus.value).toBe('idle')
    expect(editor.traceFrames.value).toEqual([])
  })

  it('counts a TAQ as saved only once it has an ID of its own', async () => {
    const { editor } = editorWith(async id => taq(id))
    editor.reset()
    expect(editor.automationId.value).toBe('0')
    expect(editor.isSaved.value).toBe(false)

    await editor.load('101')
    expect(editor.isSaved.value).toBe(true)
  })
})
