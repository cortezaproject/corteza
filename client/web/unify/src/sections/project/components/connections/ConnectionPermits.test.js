import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectionPermits from './ConnectionPermits.vue'
import { auth, connector, rolesWith } from './fixtures'

const CheckboxStub = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

const EDIT_SETUP = { setup: ['read', 'edit'] }

describe.each(['cards', 'list'])('ConnectionPermits as %s', view => {
  let api

  const mountPermits = (api, props = {}) =>
    mountWithContext(
      ConnectionPermits,
      { systemAPI: api, auth },
      {
        props: {
          project: { projectID: '11', rootProjectID: '10' },
          editable: true,
          view,
          ...props,
        },
        global: { stubs: { Checkbox: CheckboxStub, ProgressSpinner: true } },
      },
    )

  const useRoles = builder => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(builder) })
  }

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    useRoles(EDIT_SETUP)
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [
        connector('2', 'GitHub', { permitted: true }),
        connector('1', 'Asana'),
        connector('3', 'Gmail', { permitted: true, configured: 2 }),
      ],
    })
    api.projectSetConnections = vi.fn(async ({ connectionIDs }) => ({
      set: ['1', '2', '3'].map(id =>
        connector(id, { 1: 'Asana', 2: 'GitHub', 3: 'Gmail' }[id], {
          permitted: connectionIDs.includes(id),
        }),
      ),
    }))
  })

  it('lists every installed connector by name with its tag and the count', async () => {
    const w = mountPermits(api)
    await flushPromises()

    expect(api.projectListConnections).toHaveBeenCalledWith({ projectID: '11' })
    expect(w.findAll('[data-test-id="cp-name"]').map(n => n.text())).toEqual([
      'Asana',
      'GitHub',
      'Gmail',
    ])
    expect(w.find('[data-test-id="cp-tag-1"]').text()).toBe(
      'project.console.connections.permits.notPermitted',
    )
    expect(w.find('[data-test-id="cp-tag-2"]').text()).toBe(
      'project.console.connections.permits.permitted',
    )
    expect(w.find('[data-test-id="cp-count"]').exists()).toBe(true)
    expect(w.vm.$.setupState.counts).toEqual({ permitted: 2, total: 3 })
  })

  it('ticking a connector saves the whole list with it added', async () => {
    const w = mountPermits(api)
    await flushPromises()

    await w.find('[data-test-id="cp-row-1"] input').setValue(true)
    await flushPromises()

    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['2', '3', '1'],
    })
    expect(w.find('[data-test-id="cp-tag-1"]').text()).toBe(
      'project.console.connections.permits.permitted',
    )
  })

  it('unticking saves the list without it; one with connections stays ticked', async () => {
    const w = mountPermits(api)
    await flushPromises()

    expect(w.find('[data-test-id="cp-row-3"] input').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test-id="cp-in-use-3"]').exists()).toBe(true)

    await w.find('[data-test-id="cp-row-2"] input').setValue(false)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['3'],
    })
  })

  it.each([
    ['a version that is not a draft', { editable: false }, EDIT_SETUP],
    [
      'a role without Edit on Setup › Connections',
      {},
      { setup: ['read', 'edit'], 'setup.connections': ['read'] },
    ],
  ])('is read-only on %s', async (_, props, builder) => {
    useRoles(builder)
    const w = mountPermits(api, props)
    await flushPromises()

    const boxes = w.findAll('[data-test-id^="cp-row-"] input')
    expect(boxes).toHaveLength(3)
    for (const b of boxes) expect(b.attributes('disabled')).toBeDefined()
    expect(w.find('[data-test-id="cp-read-only"]').exists()).toBe(true)
  })

  it('names a permitted connector that is no longer installed and keeps it permitted', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [connector('9', 'Old', { permitted: true, missing: true }), connector('2', 'GitHub')],
    })
    const w = mountPermits(api)
    await flushPromises()

    expect(w.find('[data-test-id="cp-missing-9"]').exists()).toBe(true)
    await w.find('[data-test-id="cp-row-2"] input').setValue(true)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['9', '2'],
    })
  })

  it('lists app-store connectors among the installed ones, marked, and ticking one saves it', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [
        connector('2', 'GitHub', { permitted: true }),
        connector('77', 'Notion', { installable: true }),
        connector('1', 'Asana'),
      ],
    })
    const w = mountPermits(api)
    await flushPromises()

    expect(w.findAll('[data-test-id="cp-name"]').map(n => n.text())).toEqual([
      'Asana',
      'GitHub',
      'Notion',
    ])
    expect(w.find('[data-test-id="cp-app-store-tag-77"]').text()).toBe(
      'project.console.connections.permits.appStoreTag',
    )
    expect(w.find('[data-test-id="cp-app-store-tag-1"]').exists()).toBe(false)

    await w.find('[data-test-id="cp-row-77"] input').setValue(true)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['2', '77'],
    })
  })

  it("shows the server's refusal and keeps the list as it was", async () => {
    const toast = { toastErrorHandler: vi.fn(() => vi.fn()) }
    api.projectSetConnections = vi.fn().mockRejectedValue(new Error('project is locked'))
    const w = mountWithContext(
      ConnectionPermits,
      { systemAPI: api, auth, additionalProvides: { $toast: toast } },
      {
        props: { project: { projectID: '11', rootProjectID: '10' }, editable: true, view },
        global: { stubs: { Checkbox: CheckboxStub, ProgressSpinner: true } },
      },
    )
    await flushPromises()

    await w.find('[data-test-id="cp-row-1"] input').setValue(true)
    await flushPromises()

    expect(toast.toastErrorHandler).toHaveBeenCalledWith(
      'project.console.connections.permits.saveFailed',
    )
    expect(toast.toastErrorHandler.mock.results[0].value).toHaveBeenCalledWith(
      expect.objectContaining({ message: 'project is locked' }),
    )
    expect(w.find('[data-test-id="cp-tag-1"]').text()).toBe(
      'project.console.connections.permits.notPermitted',
    )
  })
})
