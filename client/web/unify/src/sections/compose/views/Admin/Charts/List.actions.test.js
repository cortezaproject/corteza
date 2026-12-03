import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// A chart's row menu exports through the export dialog, on that chart alone,
// and only where its namespace may travel.

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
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

const listed = vi.hoisted(() => ({ items: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { ref } = await import('vue')
  listed.items = ref([])
  return {
    changedAtField: header => ({ key: 'changedAt', header }),
    changedAtText: () => '',
    useConfirmDelete: () => ({ confirmDelete: vi.fn() }),
    usePermissions: () => ({ open: vi.fn() }),
    useResourceList: () => ({
      items: listed.items,
      loading: ref(false),
      filter: ref({ query: '' }),
      sorting: ref({}),
      pagination: ref({}),
      handleSort: vi.fn(),
      handlePageChange: vi.fn(),
      filterList: vi.fn(),
    }),
    useChartStore: () => ({ delete: vi.fn() }),
    components: {
      CViewContainer: { name: 'CViewContainer', template: '<div><slot /></div>' },
      CResourceList: {
        name: 'CResourceList',
        props: { actionItems: { type: Function, default: undefined } },
        methods: { hideActionsMenu() {} },
        template: '<div><slot name="header" /></div>',
      },
    },
  }
})

import { components } from '@planetcrust/human-vue'
import List from './List.vue'

const { CResourceList } = components

const chart = {
  chartID: 'C1',
  handle: 'pipeline',
  name: 'Pipeline',
  canGrant: true,
  canExportChart: true,
}

let wrapper

async function mountList(namespace) {
  wrapper = mount(List, {
    props: { namespace },
    global: {
      stubs: {
        Teleport: true,
        Button: true,
        Popover: true,
        Dialog: true,
        CPermissionsButton: true,
        ItemTile: true,
      },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn() },
        $ComposeAPI: { chartListCancellable: vi.fn() },
      },
    },
  })
  await flushPromises()
  return wrapper
}

const rowLabels = () =>
  wrapper
    .findComponent(CResourceList)
    .props('actionItems')(chart)
    .map(i => i.label)

afterEach(() => {
  listed.items.value = []
  wrapper?.unmount()
  wrapper = null
})

describe('Chart list row export', () => {
  it('opens the export dialog on the one chart from its row', async () => {
    await mountList({ namespaceID: 'NS1', slug: 'crm', canExportCharts: true, canGrant: true })
    const items = wrapper.findComponent(CResourceList).props('actionItems')(chart)
    items.find(i => i.label === 'general.label.export').command()
    await flushPromises()

    expect(wrapper.findComponent({ name: 'ExportDialog' }).props()).toMatchObject({
      visible: true,
      kind: 'chart',
      select: ['chart:crm/pipeline'],
      name: 'Pipeline',
    })
  })

  it('offers no export from the row for a namespace of a project', async () => {
    await mountList({ namespaceID: 'NS1', canExportCharts: true, projectID: '7' })
    expect(rowLabels()).not.toContain('general.label.export')
  })

  it('offers no export from the row where the namespace does not let charts be exported', async () => {
    await mountList({ namespaceID: 'NS1', canExportNamespace: true, canExportCharts: false })
    expect(rowLabels()).not.toContain('general.label.export')
  })

  it('offers no export from the row for a chart the caller may not export', async () => {
    await mountList({ namespaceID: 'NS1', canExportCharts: true })
    const labels = wrapper
      .findComponent(CResourceList)
      .props('actionItems')({ ...chart, canExportChart: false })
      .map(i => i.label)
    expect(labels).not.toContain('general.label.export')
  })
})

describe('Chart list toolbar', () => {
  const button = id => wrapper.find(`[data-test-id="${id}"]`)

  it('shows Import and Export only with the namespace letting charts be imported and exported', async () => {
    await mountList({ namespaceID: 'NS1', canExportNamespace: true })
    expect(button('button-import-chart').exists()).toBe(false)
    expect(button('button-export-listed').exists()).toBe(false)
    wrapper.unmount()

    await mountList({ namespaceID: 'NS1', canImportCharts: true, canExportCharts: true })
    expect(button('button-import-chart').exists()).toBe(true)
    expect(button('button-export-listed').exists()).toBe(true)
  })

  it('exports the listed charts the caller may each export, through the export dialog', async () => {
    listed.items.value = [chart, { chartID: 'C2', handle: 'secret', canExportChart: false }]
    await mountList({ namespaceID: 'NS1', slug: 'crm', canExportCharts: true })

    wrapper.vm.$.setupState.exportListed()
    await flushPromises()
    expect(wrapper.findComponent({ name: 'ExportDialog' }).props()).toMatchObject({
      visible: true,
      kind: 'chart',
      select: ['chart:crm/pipeline'],
      name: 'general.transfer.export.charts',
    })
  })

  it('greys Export out when no listed chart may be exported', async () => {
    await mountList({ namespaceID: 'NS1', canExportCharts: true })
    expect(button('button-export-listed').attributes('disabled')).toBe('true')
  })
})
