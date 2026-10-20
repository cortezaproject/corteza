import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// The builder keeps one editor while it moves between TAQs; each TAQ it loads
// starts with an undo history of its own.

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
// The real library stays, so the composables the editor leans on (such as
// useSaveConflict) behave; only the two the test steers are replaced.
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

import { useFlowEditor } from './useFlowEditor'

async function loaded() {
  const automationAPI = {
    ngAutomationRead: vi.fn(async ({ automationID }: { automationID: string }) => ({
      automationID,
      enabled: true,
      meta: { short: automationID === '7' ? 'Flag budget' : 'Other' },
    })),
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
  return { editor }
}

describe('useFlowEditor history', () => {
  it('starts a fresh history when another TAQ loads into the same editor', async () => {
    const { editor } = await loaded()
    editor.nodes.value = [{ id: 'x', type: 'step', position: { x: 0, y: 0 }, data: {} } as never]
    editor.saveToHistory()
    expect(editor.canUndo.value).toBe(true)

    await editor.load('8')
    await flushPromises()

    expect(editor.name.value).toBe('Other')
    expect(editor.canUndo.value).toBe(false)
    expect(editor.isDirty.value).toBe(false)
  })
})
