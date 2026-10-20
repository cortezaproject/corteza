import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// The TAQ's own settings — name, description, labels, run as, enabled — are
// edits like any graph change: they mark the TAQ unsaved, undo and redo, and
// reach the server only on save.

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
    ngAutomationRead: vi.fn(async () => ({
      automationID: '7',
      enabled: true,
      runAs: '0',
      meta: { short: 'Flag budget', description: 'Old' },
    })),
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

describe('useFlowEditor settings', () => {
  it('starts clean after load', async () => {
    const { editor } = await loaded()
    expect(editor.isDirty.value).toBe(false)
  })

  it('marks a change of enabled unsaved, and undo restores it', async () => {
    const { editor } = await loaded()

    editor.updateSettings({ enabled: false })
    expect(editor.enabled.value).toBe(false)
    expect(editor.isDirty.value).toBe(true)

    editor.undo()
    expect(editor.enabled.value).toBe(true)
    expect(editor.isDirty.value).toBe(false)

    editor.redo()
    expect(editor.enabled.value).toBe(false)
  })

  it('marks a change of run as unsaved and saves it', async () => {
    const { editor, automationAPI } = await loaded()

    editor.updateSettings({ runAs: '42' })
    expect(editor.isDirty.value).toBe(true)

    await editor.save()
    expect(automationAPI.ngAutomationUpdate.mock.calls[0][0]).toMatchObject({ runAs: '42' })
    expect(editor.isDirty.value).toBe(false)
  })

  it('renames without saving', async () => {
    const { editor, automationAPI } = await loaded()

    editor.updateSettings({ meta: { short: 'Renamed', description: 'New' } })

    expect(editor.name.value).toBe('Renamed')
    expect(editor.isDirty.value).toBe(true)
    expect(automationAPI.ngAutomationUpdate).not.toHaveBeenCalled()
  })
})
