import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// A compose module's RBAC resource is `module/<namespaceID>/<moduleID>`, and
// the server rejects any other shape outright. The permission dialog swallows
// that rejection and draws an empty rule list, so a malformed resource here
// costs a dead button and no error anywhere — these assert the exact strings.

const openPermissions = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

const Menu = {
  name: 'Menu',
  props: {
    model: { type: Array, default: () => [] },
  },
  template: '<div />',
}

vi.mock('@planetcrust/human-vue', () => ({
  changedAtField: header => ({ key: 'changedAt', header }),
  changedAtText: () => '',
  useConfirmDelete: () => ({ confirmDelete: vi.fn() }),
  useModuleConsequences: () => ({
    dialog: { visible: false, title: '', changes: [] },
    ask: vi.fn(() => Promise.resolve({ go: true, confirmed: false, kept: [] })),
    onConfirm: vi.fn(),
    onDiscard: vi.fn(),
  }),
  usePermissions: () => ({ open: openPermissions }),
  useResourceList: () => ({
    items: ref([]),
    loading: ref(false),
    filter: ref({ query: '' }),
    sorting: ref({}),
    pagination: ref({}),
    handleSort: vi.fn(),
    handlePageChange: vi.fn(),
    filterList: vi.fn(),
  }),
  useModuleStore: () => ({ delete: vi.fn() }),
  components: {
    CConsequencesDialog: { name: 'CConsequencesDialog', template: '<div />' },
    CViewContainer: { name: 'CViewContainer', template: '<div><slot /></div>' },
    CResourceList: {
      name: 'CResourceList',
      props: {
        actionItems: { type: Function, default: undefined },
      },
      methods: {
        hideActionsMenu() {},
      },
      template: '<div><slot name="header" /></div>',
    },
    CRouterLinkButton: { template: '<div />' },
  },
  filters: { locFullDateTime: v => v },
}))

vi.mock('@/components/transfer/ImportDialog.vue', () => ({
  default: {
    name: 'ImportDialog',
    props: ['visible'],
    template: '<div />',
  },
}))

vi.mock('@/components/transfer/ExportDialog.vue', () => ({
  default: {
    name: 'ExportDialog',
    props: ['visible', 'kind', 'select', 'name'],
    template: '<div />',
  },
}))

import { components } from '@planetcrust/human-vue'
import List from './List.vue'

const { CResourceList } = components

const namespace = { namespaceID: 'NS1', canGrant: true, canExportModules: true }
const module = { moduleID: 'M1', name: 'Leads', canGrant: true, canExportModule: true }

let wrapper

async function mountList(ns = namespace) {
  wrapper = mount(List, {
    props: { namespace: ns },
    global: {
      components: { Menu },
      stubs: { teleport: true, Teleport: true, Button: true, Tag: true },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
        $ComposeAPI: { moduleListCancellable: vi.fn() },
      },
    },
  })
  await flushPromises()
  return wrapper
}

function resourcesOf(items) {
  return items.map(i => {
    openPermissions.mockClear()
    i.command()
    return openPermissions.mock.calls[0][0].resource
  })
}

beforeEach(() => openPermissions.mockClear())

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('Module list permissions', () => {
  it('scopes the header menu to every module in the namespace', async () => {
    await mountList()
    const items = wrapper.findComponent(Menu).props('model')

    expect(resourcesOf(items)).toEqual([
      'corteza::compose:module/NS1/*',
      'corteza::compose:module-field/NS1/*/*',
      'corteza::compose:record/NS1/*/*',
    ])
  })

  it('scopes the row menu to the one module', async () => {
    await mountList()
    const items = wrapper
      .findComponent(CResourceList)
      .props('actionItems')(module)
      .filter(i => i.icon === 'pi pi-lock')

    expect(resourcesOf(items)).toEqual([
      'corteza::compose:module/NS1/M1',
      'corteza::compose:module-field/NS1/M1/*',
      'corteza::compose:record/NS1/M1/*',
    ])
  })

  it('names the module in the row menu, and nothing in the header menu', async () => {
    await mountList()

    const header = wrapper.findComponent(Menu).props('model')
    header[0].command()
    expect(openPermissions.mock.calls[0][0].target).toBeUndefined()

    openPermissions.mockClear()
    const row = wrapper
      .findComponent(CResourceList)
      .props('actionItems')(module)
      .filter(i => i.icon === 'pi pi-lock')
    row[1].command()
    expect(openPermissions.mock.calls[0][0]).toMatchObject({
      title: 'Leads',
      target: 'Leads',
      allSpecific: true,
    })
  })

  it('opens the export dialog on the one module from its row', async () => {
    await mountList({ ...namespace, slug: 'crm' })
    const items = wrapper.findComponent(CResourceList).props('actionItems')({
      ...module,
      handle: 'leads',
    })
    items.find(i => i.label === 'general.label.export').command()
    await flushPromises()

    expect(wrapper.findComponent({ name: 'ExportDialog' }).props()).toMatchObject({
      visible: true,
      kind: 'module',
      select: ['module:crm/leads'],
      name: 'Leads',
    })
  })

  it('offers no export from the row for a namespace of a project', async () => {
    await mountList({ ...namespace, projectID: '7' })
    const labels = wrapper
      .findComponent(CResourceList)
      .props('actionItems')(module)
      .map(i => i.label)

    expect(labels).not.toContain('general.label.export')
  })
})

describe('Module list export and import', () => {
  const rowLabels = (ns, mod) =>
    wrapper
      .findComponent(CResourceList)
      .props('actionItems')(mod)
      .map(i => i.label)
  const button = id => wrapper.find(`[data-test-id="${id}"]`)

  it("offers no export from the row without the module's own export", async () => {
    await mountList(namespace)
    expect(rowLabels(namespace, { ...module, canExportModule: false })).not.toContain(
      'general.label.export',
    )
  })

  it('offers no export from the row where the namespace does not let modules be exported', async () => {
    const ns = { ...namespace, canExportNamespace: true, canExportModules: false }
    await mountList(ns)
    expect(rowLabels(ns, module)).not.toContain('general.label.export')
  })

  it('shows Import only with modules.import and Export only with modules.export', async () => {
    await mountList({ namespaceID: 'NS1', canCreateModule: true, canExportNamespace: true })
    expect(button('button-import-module').exists()).toBe(false)
    expect(button('button-export-listed').exists()).toBe(false)
    wrapper.unmount()

    await mountList({ namespaceID: 'NS1', canImportModules: true, canExportModules: true })
    expect(button('button-import-module').exists()).toBe(true)
    expect(button('button-export-listed').exists()).toBe(true)
  })

  it('opens the import dialog from the toolbar', async () => {
    await mountList({ namespaceID: 'NS1', canImportModules: true })
    expect(wrapper.findComponent({ name: 'ImportDialog' }).props('visible')).toBe(false)
    wrapper.vm.$.setupState.importOpen = true
    await flushPromises()
    expect(wrapper.findComponent({ name: 'ImportDialog' }).props('visible')).toBe(true)
  })
})
