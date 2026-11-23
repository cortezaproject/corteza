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

vi.mock('@/components/transfer/ExportDialog.vue', () => ({
  default: {
    name: 'ExportDialog',
    props: ['visible', 'kind', 'select', 'name'],
    template: '<div />',
  },
}))

vi.mock('@planetcrust/human-vue', () => ({
  changedAtField: header => ({ key: 'changedAt', header }),
  changedAtText: () => '',
  useConfirmDelete: () => ({ confirmDelete: vi.fn() }),
  usePermissions: () => ({ open: vi.fn() }),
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
}))

import { components } from '@planetcrust/human-vue'
import List from './List.vue'

const { CResourceList } = components

const chart = { chartID: 'C1', handle: 'pipeline', name: 'Pipeline', canGrant: true }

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
  wrapper?.unmount()
  wrapper = null
})

describe('Chart list row export', () => {
  it('opens the export dialog on the one chart from its row', async () => {
    await mountList({ namespaceID: 'NS1', slug: 'crm', canExportNamespace: true, canGrant: true })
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
    await mountList({ namespaceID: 'NS1', canExportNamespace: true, projectID: '7' })
    expect(rowLabels()).not.toContain('general.label.export')
  })

  it('offers no export from the row where the namespace may not be exported', async () => {
    await mountList({ namespaceID: 'NS1', canExportCharts: true })
    expect(rowLabels()).not.toContain('general.label.export')
  })
})
