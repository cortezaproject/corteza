import { describe, it, expect, vi, beforeEach } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A TAQ that belongs to a project carries its projectID through the builder,
// starts disabled when created from a project, and cannot be saved once its
// project revision is no longer a draft.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

const replace = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace, currentRoute: { value: { params: {} } } }),
}))

// The real library stays, so the composables the editor leans on (such as
// useSaveConflict) behave; only the two the test steers are replaced.
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

const store = {
  functions: [],
  triggers: [],
  updateInList: () => {},
  ensureCatalog: vi.fn(async () => {}),
}

import { useFlowEditor } from './useFlowEditor'

function setup(projects: Record<string, string>, taq: Record<string, unknown> = {}) {
  const automationAPI = {
    ngAutomationRead: vi.fn(async () => ({ automationID: '7', ...taq })),
    ngAutomationCreate: vi.fn(async (d: Record<string, unknown>) => ({ ...d, automationID: '8' })),
    ngAutomationUpdate: vi.fn(async (d: Record<string, unknown>) => d),
  }
  const systemAPI = {
    projectRead: vi.fn(async ({ projectID }: { projectID: string }) => {
      if (!(projectID in projects)) throw new Error('not found')
      return { projectID, status: projects[projectID] }
    }),
  }

  let editor!: ReturnType<typeof useFlowEditor>
  mount(
    defineComponent({
      setup() {
        editor = useFlowEditor()
        return () => null
      },
    }),
    {
      global: {
        provide: { $AutomationAPI: automationAPI, $SystemAPI: systemAPI, $toast: null },
      },
    },
  )

  return { editor, automationAPI, systemAPI }
}

describe('useFlowEditor project ownership', () => {
  beforeEach(() => replace.mockReset())

  it('creates a TAQ from a project disabled and in that project', async () => {
    const { editor, automationAPI } = setup({ '100': 'draft' })

    editor.reset({ projectID: '100' })
    await flushPromises()

    expect(editor.automation.value.enabled).toBe(false)
    expect(editor.readOnly.value).toBe(false)

    await editor.save()
    expect(automationAPI.ngAutomationCreate).toHaveBeenCalledOnce()
    expect(automationAPI.ngAutomationCreate.mock.calls[0][0]).toMatchObject({
      projectID: '100',
      enabled: false,
    })
    expect(editor.automation.value.projectID).toBe('100')
  })

  it('keeps a TAQ outside any project enabled by default', async () => {
    const { editor, systemAPI } = setup({})

    editor.reset()
    await flushPromises()

    expect(editor.automation.value.enabled).toBe(true)
    expect(editor.readOnly.value).toBe(false)
    expect(systemAPI.projectRead).not.toHaveBeenCalled()
  })

  it('sends the projectID on update', async () => {
    const { editor, automationAPI } = setup({ '100': 'draft' }, { projectID: '100' })

    await editor.load('7')
    await editor.save()

    expect(automationAPI.ngAutomationUpdate.mock.calls[0][0]).toMatchObject({
      automationID: '7',
      projectID: '100',
    })
  })

  it("loads the catalog of the TAQ's own project", async () => {
    const { editor } = setup({ '100': 'draft' }, { projectID: '100' })

    await editor.load('7')

    expect(store.ensureCatalog).toHaveBeenLastCalledWith('100')
  })

  it.each(['active', 'deprecated'])('locks a TAQ of an %s project', async status => {
    const { editor, automationAPI } = setup({ '100': status }, { projectID: '100' })

    await editor.load('7')
    await nextTick()

    expect(editor.projectStatus.value).toBe(status)
    expect(editor.readOnly.value).toBe(true)

    await editor.save()
    expect(automationAPI.ngAutomationUpdate).not.toHaveBeenCalled()
  })

  it('locks a TAQ whose project cannot be read', async () => {
    const { editor } = setup({}, { projectID: '404' })

    await editor.load('7')

    expect(editor.readOnly.value).toBe(true)
  })
})
