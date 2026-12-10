import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createTestPinia } from '@planetcrust/human-test-utils'
import { reactive, ref } from 'vue'
import PrimeVue from 'primevue/config'
import InputNumber from 'primevue/inputnumber'

// The builder renders a layout, so it has to fetch one. Reading the namespace's
// cached set instead leaves it on its "no layout yet" empty state for every page
// created since that set was loaded — including the record pages the module
// editor's own buttons make, whose primary layout the server creates server-side.

const route = reactive({
  name: 'admin.pages.builder',
  params: { slug: 'ns', pageID: 'P1' },
  query: {},
})

const router = { push: vi.fn(), replace: vi.fn() }

const routeGuards = { leave: [], update: [] }
vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
  onBeforeRouteLeave: g => routeGuards.leave.push(g),
  onBeforeRouteUpdate: g => routeGuards.update.push(g),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('primevue/useconfirm', () => ({
  useConfirm: () => ({ require: vi.fn() }),
}))

let pages
let layoutsByPage

const pageStore = {
  getByID: vi.fn(id => pages[id]),
  findByID: vi.fn(({ pageID }) => Promise.resolve(pages[pageID])),
  update: vi.fn(p => Promise.resolve(p)),
}
const pageLayoutStore = {
  getByPageID: vi.fn(() => []),
  findByPageID: vi.fn(({ pageID }) => Promise.resolve(layoutsByPage[pageID] || [])),
  create: vi.fn(),
  update: vi.fn(),
  delete: vi.fn(),
}
const moduleStore = { getByID: () => null }

vi.mock('@planetcrust/human-vue', async () => ({
  resourceKind: (await vi.importActual('@planetcrust/human-vue/src/utils/resourceKinds'))
    .resourceKind,
  pageBlock: (await vi.importActual('@planetcrust/human-vue/src/utils/pageBlocks')).pageBlock,
  usePageStore: () => pageStore,
  usePageLayoutStore: () => pageLayoutStore,
  useModuleStore: () => moduleStore,
  useHistoryBack: () => vi.fn(),
  useDraftGuard: () => ({
    isDirty: { value: false },
    capture: vi.fn(),
    reset: vi.fn(),
    markSaved: vi.fn(),
  }),
  useRBACStore: () => ({ can: () => true, canGlobal: () => true }),
  // A pass-through conflict: the save runs with no stamp and never opens.
  useSaveConflict: ({ save }) => ({
    run: () => save(undefined),
    overwrite: () => save(undefined),
    reload: vi.fn(),
    keepEditing: vi.fn(),
    open: ref(false),
    conflict: ref(null),
    busy: ref(false),
  }),
  usePresence: () => ({ others: ref([]), count: ref(0) }),
  buildScope: () => ({}),
  buildExprScope: () => ({}),
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Page: class {
      constructor(p = {}) {
        Object.assign(this, p)
      }
    },
    PageBlockMaker: i => ({ ...i }),
  },
  NoID: '0',
}))

vi.mock('@/sections/compose/components/PageBlocks/Grid.vue', () => ({
  default: { props: ['blocks'], template: '<div />' },
}))

import Builder from './Builder.vue'
import Grid from '@/sections/compose/components/PageBlocks/Grid.vue'

// Globally registered in the app, so `shallow` has nothing to stub them from
// and each warns once per mount — noise that buries the test's own output.
const GLOBAL_COMPONENTS = Object.fromEntries(
  [
    'Button',
    'ButtonGroup',
    'CEditorActions',
    'CExpressionHint',
    'CFormGroup',
    'CInputExpression',
    'CInputRole',
    'Checkbox',
    'Dialog',
    'Divider',
    'CFormSection',
    'InputNumber',
    'InputText',
    'ProgressSpinner',
    'Select',
    'Tab',
    'TabList',
    'TabPanel',
    'TabPanels',
    'Tabs',
  ].map(name => [name, true]),
)

let wrapper

async function mountBuilder({ stubs = {}, components = {}, plugins = [] } = {}) {
  wrapper = mount(Builder, {
    props: { namespace: { namespaceID: 'N1' } },
    global: {
      plugins,
      components,
      stubs: { teleport: true, Teleport: true, ...GLOBAL_COMPONENTS, ...stubs },
      directives: { tooltip: {}, focus: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: () => vi.fn() },
        $ComposeAPI: {},
        $SystemAPI: {},
        $Settings: { get: () => undefined },
        $Auth: { user: { userID: 'U1', roles: [] } },
        $eventBus: null,
      },
      renderStubDefaultSlot: false,
    },
    shallow: true,
  })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

beforeEach(() => {
  createTestPinia({ $ComposeAPI: {}, $SystemAPI: {} })
  route.params = { slug: 'ns', pageID: 'P1' }
  route.query = {}
  pageStore.findByID.mockClear()
  pageLayoutStore.findByPageID.mockClear()
  pageLayoutStore.getByPageID.mockClear()
  pages = { P1: { pageID: 'P1', title: 'A page', blocks: [], moduleID: '0' } }
  layoutsByPage = { P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [] }] }
})

describe('page builder load', () => {
  it('fetches the page rather than reading the namespace cache', async () => {
    await mountBuilder()

    expect(pageStore.findByID).toHaveBeenCalledWith({
      namespaceID: 'N1',
      pageID: 'P1',
      force: true,
    })
  })

  it('fetches the layouts rather than reading the namespace cache', async () => {
    await mountBuilder()

    expect(pageLayoutStore.findByPageID).toHaveBeenCalledWith({
      namespaceID: 'N1',
      pageID: 'P1',
      force: true,
    })
    expect(pageLayoutStore.getByPageID).not.toHaveBeenCalled()
  })

  it('opens a layout the namespace cache never held', async () => {
    // What the reported defect looks like: the layout exists server-side, made
    // alongside the page, and the cached set predates it.
    pageLayoutStore.getByPageID.mockReturnValue([])

    await mountBuilder()

    expect(wrapper.text()).not.toContain('page.build.noLayout')
  })

  it('shows the empty state only when the page genuinely has no layout', async () => {
    layoutsByPage = { P1: [] }

    await mountBuilder()

    expect(wrapper.text()).toContain('page.build.noLayout')
  })
})

describe('page builder layout blocks', () => {
  it('places a block only once when the layout references it twice', async () => {
    // Older layouts could list the same block twice after a double paste
    pages.P1.blocks = [{ blockID: 'B1', kind: 'Content', meta: {} }]
    layoutsByPage = {
      P1: [
        {
          pageLayoutID: 'L1',
          pageID: 'P1',
          blocks: [
            { blockID: 'B1', xywh: [0, 0, 48, 15] },
            { blockID: 'B1', xywh: [0, 15, 48, 15] },
          ],
        },
      ],
    }

    await mountBuilder()

    const grid = wrapper.findComponent(Grid)
    expect(grid.props('blocks').map(b => b.blockID)).toEqual(['B1'])
  })
})

// A block's requirements can depend on the page it sits on: an iframe's source
// field has a record to read only on a record page.
describe('page builder block issues', () => {
  const placeIFrame = validate => {
    pages.P1.blocks = [{ blockID: 'B1', kind: 'IFrame', meta: {}, validate }]
    layoutsByPage = {
      P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [{ blockID: 'B1', xywh: [0, 0, 48, 15] }] }],
    }
  }

  it('tells each block it is not on a record page', async () => {
    const validate = vi.fn(() => [])
    placeIFrame(validate)

    await mountBuilder()
    void wrapper.vm.blockIssues

    expect(validate).toHaveBeenCalledWith({ recordPage: false })
  })

  it('tells each block it is on a record page', async () => {
    const validate = vi.fn(() => [])
    placeIFrame(validate)
    pages.P1 = { ...pages.P1, moduleID: 'M1', isRecordPage: true }

    await mountBuilder()
    void wrapper.vm.blockIssues

    expect(validate).toHaveBeenCalledWith({ recordPage: true })
  })
})

// Off is stored as '', the way Corteza stores it; the select spells it 'disabled'.
describe('page builder magnify setting', () => {
  async function openEditor(options) {
    pages.P1.blocks = [{ blockID: 'B1', kind: 'Chart', meta: {}, options }]
    layoutsByPage = {
      P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [{ blockID: 'B1', xywh: [0, 0, 48, 15] }] }],
    }
    await mountBuilder()
    wrapper.vm.editBlock('B1')
    await flushPromises()
  }

  it('shows Disabled for a block stored with magnification off', async () => {
    await openEditor({ magnifyOption: '' })

    expect(wrapper.vm.magnifyOption).toBe('disabled')
  })

  it('writes nothing into the block when the editor opens', async () => {
    await openEditor({ magnifyOption: '' })

    expect(wrapper.vm.editingBlock.options.magnifyOption).toBe('')
  })

  it('stores Disabled as empty and keeps the other choices', async () => {
    await openEditor({ magnifyOption: '' })

    wrapper.vm.magnifyOption = 'fullscreen'
    expect(wrapper.vm.editingBlock.options.magnifyOption).toBe('fullscreen')

    wrapper.vm.magnifyOption = 'disabled'
    expect(wrapper.vm.editingBlock.options.magnifyOption).toBe('')
  })
})

// Appearance is the block's `style.wrap.kind`, one of four looks; any other
// stored value reads as a card and is left as stored until one is picked.
describe('page builder appearance setting', () => {
  async function openEditor(style) {
    pages.P1.blocks = [{ blockID: 'B1', kind: 'Chart', meta: {}, options: {}, style }]
    layoutsByPage = {
      P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [{ blockID: 'B1', xywh: [0, 0, 48, 15] }] }],
    }
    await mountBuilder()
    wrapper.vm.editBlock('B1')
    await flushPromises()
  }

  it('offers the four looks', async () => {
    await openEditor({ wrap: { kind: 'card' } })

    expect(wrapper.vm.appearanceOptions.map(o => o.value)).toEqual([
      'card',
      'borderless',
      'outline',
      'plain',
    ])
  })

  it('reads a value it does not know as a card, writing nothing', async () => {
    await openEditor({ wrap: { kind: 'legacy' } })

    expect(wrapper.vm.appearance).toBe('card')
    expect(wrapper.vm.editingBlock.style.wrap.kind).toBe('legacy')
  })

  it('stores the picked look', async () => {
    await openEditor({ wrap: { kind: 'plain' } })
    expect(wrapper.vm.appearance).toBe('plain')

    wrapper.vm.appearance = 'outline'
    expect(wrapper.vm.editingBlock.style.wrap.kind).toBe('outline')
  })
})

// The field's own blur writes the typed value back after the handler runs.
describe('page builder refresh rate', () => {
  const PASS = { template: '<div><slot /></div>' }
  const NOOP = { template: '<div />' }
  const GENERAL_ONLY = {
    props: ['value'],
    template: `<div v-if="value === 'general'"><slot /></div>`,
  }

  async function openRefresh(refreshRate) {
    pages.P1.blocks = [
      { blockID: 'B1', kind: 'Chart', meta: {}, options: { showRefresh: false, refreshRate } },
    ]
    layoutsByPage = {
      P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [{ blockID: 'B1', xywh: [0, 0, 48, 15] }] }],
    }
    await mountBuilder({
      plugins: [PrimeVue],
      components: { InputNumber, CDialog: PASS, CInputToggleCard: NOOP },
      stubs: {
        InputNumber: false,
        InputText: false,
        CDialog: false,
        Tabs: PASS,
        TabPanels: PASS,
        TabPanel: GENERAL_ONLY,
        CFormSection: PASS,
        CFormGroup: PASS,
      },
    })
    wrapper.vm.editBlock('B1')
    await flushPromises()
    return wrapper.findComponent(InputNumber).find('input')
  }

  async function typeAndLeave(input, value) {
    await input.trigger('focus')
    input.element.value = value
    await input.trigger('input')
    await input.trigger('blur')
    await flushPromises()
  }

  it('raises a rate under five seconds to five when the field is left', async () => {
    const input = await openRefresh(0)

    await typeAndLeave(input, '2')

    expect(wrapper.vm.editingBlock.options.refreshRate).toBe(5)
    expect(input.element.value).toBe('5 s')
  })

  it('keeps off and five seconds or more as typed', async () => {
    const input = await openRefresh(0)

    await typeAndLeave(input, '0')
    expect(wrapper.vm.editingBlock.options.refreshRate).toBe(0)

    await typeAndLeave(input, '12')
    expect(wrapper.vm.editingBlock.options.refreshRate).toBe(12)
  })
})

describe('page builder while a block is configured', () => {
  // A guard that answers false cancels the route change.
  const allowed = kind => routeGuards[kind].every(g => g({}, {}) !== false)

  it('lets nothing leave the builder or change its route until the settings close', async () => {
    routeGuards.leave.length = 0
    routeGuards.update.length = 0
    pages.P1.blocks = [{ blockID: 'B1', kind: 'Chart', meta: {}, options: {} }]
    layoutsByPage = {
      P1: [{ pageLayoutID: 'L1', pageID: 'P1', blocks: [{ blockID: 'B1', xywh: [0, 0, 48, 15] }] }],
    }
    await mountBuilder()
    expect(allowed('leave')).toBe(true)
    expect(allowed('update')).toBe(true)

    wrapper.vm.editBlock('B1')
    await flushPromises()
    expect(allowed('leave')).toBe(false)
    expect(allowed('update')).toBe(false)
  })
})
