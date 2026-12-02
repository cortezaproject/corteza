import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ConnectionPermits from './ConnectionPermits.vue'
import { auth, connector, rolesWith } from './fixtures'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'

const CheckboxStub = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}

const EDIT_SETUP = { setup: ['read', 'edit'] }

describe.each(['cards', 'list'])('ConnectionPermits as %s', view => {
  let api

  // Adds or removes connector `id`: its button on a card, its checkbox in the list.
  const setPermit = async (w, id, on) => {
    if (view === 'list') return w.find(`[data-test-id="cp-row-${id}"] input`).setValue(on)
    return w.find(`[data-test-id="cp-${on ? 'add' : 'remove'}-${id}"]`).trigger('click')
  }

  // Whether connector `id` is in the project: a ticked checkbox in the list, a
  // Remove from project button on a card.
  const added = (w, id) =>
    view === 'list'
      ? w.find(`[data-test-id="cp-row-${id}"]`).findComponent(CheckboxStub).props('modelValue')
      : w.find(`[data-test-id="cp-remove-${id}"]`).exists()

  // Whether connector `id` can be changed here.
  const changeable = (w, id) => {
    if (view === 'list') {
      return w.find(`[data-test-id="cp-row-${id}"] input`).attributes('disabled') === undefined
    }
    const b = w.find(
      `[data-test-id="cp-row-${id}"] [data-test-id^="cp-add-"], [data-test-id="cp-row-${id}"] [data-test-id^="cp-remove-"]`,
    )
    return b.exists() && b.attributes('disabled') === undefined
  }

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
        global: {
          components: { CDialog, CCheckbox, CInputChoices },
          stubs: { Checkbox: CheckboxStub, ProgressSpinner: true },
        },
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
    expect(added(w, '1')).toBe(false)
    expect(added(w, '2')).toBe(true)
    expect(w.find('[data-test-id="cp-count"]').exists()).toBe(true)
    expect(w.vm.$.setupState.counts).toEqual({ permitted: 2, total: 3 })
  })

  it('ticking a connector saves the whole list with it added', async () => {
    const w = mountPermits(api)
    await flushPromises()

    await setPermit(w, '1', true)
    await flushPromises()

    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['2', '3', '1'],
    })
    expect(added(w, '1')).toBe(true)
  })

  it('unticking saves the list without it; one with connections stays ticked', async () => {
    const w = mountPermits(api)
    await flushPromises()

    expect(changeable(w, '3')).toBe(false)
    expect(w.find('[data-test-id="cp-in-use-3"]').exists()).toBe(true)

    await setPermit(w, '2', false)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['3'],
    })
  })

  it.each([
    ['a version that is not a draft', { editable: false }, EDIT_SETUP, false],
    [
      'a role without Edit on Setup › Connections',
      {},
      { setup: ['read', 'edit'], 'setup.connections': ['read'] },
      true,
    ],
  ])('is read-only on %s', async (_, props, builder, notice) => {
    useRoles(builder)
    const w = mountPermits(api, props)
    await flushPromises()

    for (const id of ['1', '2', '3']) expect(changeable(w, id)).toBe(false)
    expect(w.find('[data-test-id="cp-read-only"]').exists()).toBe(notice)
  })

  it('names a permitted connector that is no longer installed and keeps it permitted', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [connector('9', 'Old', { permitted: true, missing: true }), connector('2', 'GitHub')],
    })
    const w = mountPermits(api)
    await flushPromises()

    expect(w.find('[data-test-id="cp-missing-9"]').exists()).toBe(true)
    await setPermit(w, '2', true)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['9', '2'],
    })
  })

  it('lists connectors not installed yet among the installed ones, unmarked, and adding one saves it', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [
        connector('2', 'GitHub', { permitted: true }),
        connector('77', 'Notion', { installable: true, canInstall: true }),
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
    expect(w.find('[data-test-id="cp-row-77"]').text()).not.toMatch(/app.?store|install/i)

    await setPermit(w, '77', true)
    await flushPromises()
    expect(api.projectSetConnections).toHaveBeenCalledWith({
      projectID: '11',
      connectionIDs: ['2', '77'],
    })
  })

  it('offers no app-store connector to someone who may not install it, and says why', async () => {
    api.projectListConnections = vi.fn().mockResolvedValue({
      set: [connector('77', 'Notion', { installable: true }), connector('1', 'Asana')],
    })
    const w = mountPermits(api)
    await flushPromises()

    expect(changeable(w, '77')).toBe(false)
    expect(w.find('[data-test-id="cp-install-refused-77"]').text()).toBe(
      'project.console.connections.permits.installRefused',
    )
    expect(changeable(w, '1')).toBe(true)
    expect(w.find('[data-test-id="cp-install-refused-1"]').exists()).toBe(false)
  })

  it('offers Restore for a removed connector only to someone who may install it', async () => {
    const removed = canInstall => ({
      set: [connector('9', 'Old', { permitted: true, missing: true, installID: '99', canInstall })],
    })
    api.projectListConnections = vi.fn().mockResolvedValue(removed(false))
    let w = mountPermits(api)
    await flushPromises()
    expect(w.find('[data-test-id="cp-restore-9"]').exists()).toBe(false)
    expect(w.find('[data-test-id="cp-missing-9"]').text()).toBe(
      'project.console.connections.permits.missing',
    )

    api.projectListConnections = vi.fn().mockResolvedValue(removed(true))
    w = mountPermits(api)
    await flushPromises()
    expect(w.find('[data-test-id="cp-restore-9"]').exists()).toBe(true)
    expect(w.find('[data-test-id="cp-missing-9"]').text()).toBe(
      'project.console.connections.permits.missingInstallable',
    )
  })

  it('names the provider under the title, else the connector itself', async () => {
    const gmail = connector('5', 'Gmail')
    gmail.connection.meta.tags = ['email', 'google']
    const github = connector('2', 'GitHub')
    github.connection.meta.tags = ['version-control']
    api.projectListConnections = vi.fn().mockResolvedValue({ set: [gmail, github] })
    const w = mountPermits(api)
    await flushPromises()

    expect(w.find('[data-test-id="cp-provider-5"]').text()).toMatch(
      /^(Google|system\.connections\.tags\.google)$/,
    )
    expect(w.find('[data-test-id="cp-provider-2"]').text()).toBe('GitHub')
    const gmailRow = w.find('[data-test-id="cp-row-5"]').text()
    expect(gmailRow.match(/google/gi)).toHaveLength(1)
  })

  it("shows the server's refusal and keeps the list as it was", async () => {
    const toast = { toastErrorHandler: vi.fn(() => vi.fn()) }
    api.projectSetConnections = vi.fn().mockRejectedValue(new Error('project is locked'))
    const w = mountWithContext(
      ConnectionPermits,
      { systemAPI: api, auth, additionalProvides: { $toast: toast } },
      {
        props: { project: { projectID: '11', rootProjectID: '10' }, editable: true, view },
        global: {
          components: { CDialog, CCheckbox, CInputChoices },
          stubs: { Checkbox: CheckboxStub, ProgressSpinner: true },
        },
      },
    )
    await flushPromises()

    await setPermit(w, '1', true)
    await flushPromises()

    expect(toast.toastErrorHandler).toHaveBeenCalledWith(
      'project.console.connections.permits.saveFailed',
    )
    expect(toast.toastErrorHandler.mock.results[0].value).toHaveBeenCalledWith(
      expect.objectContaining({ message: 'project is locked' }),
    )
    expect(added(w, '1')).toBe(false)
  })
})
