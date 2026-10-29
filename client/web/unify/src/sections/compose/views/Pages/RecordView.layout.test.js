import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { computed, reactive, toValue, ref } from 'vue'

// Layout conditions are evaluated against the record, so the layout must be
// picked after the record is resolved — and re-picked whenever the record or
// the mode changes. These are the paths that silently skip loadPage().

const route = reactive({
  name: 'page.record',
  params: { slug: 'ns', pageID: 'P1', recordID: 'R1' },
  query: {},
})

// replace() has to actually move the route: the view leaves edit mode by
// navigating, and a double that swallows the navigation hides every transition
// that navigation is what triggers.
function applyLocation(loc) {
  if (!loc) return
  if (loc.params) Object.assign(route.params, loc.params)
  // An object location carries its whole query; omitting the key clears it,
  // and an undefined value drops that one, as vue-router does.
  const query = { ...(loc.query || {}) }
  for (const k of Object.keys(query)) {
    if (query[k] === undefined) delete query[k]
  }
  route.query = query
}

const router = { push: vi.fn(), replace: vi.fn(applyLocation) }
const goBack = vi.fn()
const toastWarning = vi.fn()

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
  onBeforeRouteLeave: () => {},
  onBeforeRouteUpdate: () => {},
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

function makeRecord(recordID, values) {
  const rec = {
    recordID,
    values,
    ownedBy: 'U1',
    serialize: () => ({ recordID, values }),
  }
  rec.clone = () => makeRecord(recordID, { ...values })
  return rec
}

const records = {
  R1: makeRecord('R1', { status: 'open' }),
  R2: makeRecord('R2', { status: 'closed' }),
}

const pageStore = { getByID: () => page }
const pageLayoutStore = { getByPageID: () => layouts }
let recordModule
const moduleStore = {
  getByID: () => recordModule,
}
const recordStore = {
  paginationRecordIDs: [],
  findByID: vi.fn(({ recordID }) => Promise.resolve(records[recordID])),
  update: vi.fn(rec => Promise.resolve(rec)),
  create: vi.fn(rec => Promise.resolve(rec)),
}

vi.mock('@planetcrust/human-vue', () => ({
  useLeaveConfirm: () => ({ ask: vi.fn() }),
  // Pass-through conflict and empty presence: neither is what this test asks.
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
  // No deferral under test: the spinner's timing is pinned in lib/vue
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  usePageStore: () => pageStore,
  usePageLayoutStore: () => pageLayoutStore,
  useRecordStore: () => recordStore,
  useHistoryBack: () => goBack,
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CInputDelete: { template: '<div />' },
  },
}))

vi.mock('@planetcrust/human-js', () => {
  // Stands in for the page-block registry: a kind whose class carries a method
  // the renderer calls, so a block that lost its prototype is visible in a test.
  class PageBlockRecordRevisions {
    fetch() {
      return Promise.resolve([])
    }
  }

  return {
    compose: {
      Record: class {
        constructor(mod, opts = {}) {
          this.values = {}
          Object.assign(this, opts)
        }
        setValue(name, value) {
          this.values[name] = value
        }
        serialize() {
          return { values: this.values }
        }
      },
      PageBlockMaker: i =>
        i.kind === 'RecordRevisions' ? Object.assign(new PageBlockRecordRevisions(), i) : { ...i },
    },
    validator: {
      IsEmpty: v => v === undefined || v === null || v === '',
    },
  }
})

vi.mock('@/sections/compose/components/PageBlocks/Grid.vue', () => ({
  default: { props: ['blocks', 'namespace', 'page', 'record', 'loading'], template: '<div />' },
}))

import Grid from '@/sections/compose/components/PageBlocks/Grid.vue'
import RecordView from './RecordView.vue'

let page
let layouts
let expressionEvaluate
let wrapper

// Variables of every layout-condition evaluation, in order
function layoutEvaluations() {
  return expressionEvaluate.mock.calls
    .filter(([{ expressions }]) => Object.keys(expressions).some(id => id.startsWith('L')))
    .map(([{ variables }]) => variables)
}

// Variables of every block-condition evaluation, in order
function blockEvaluations() {
  return expressionEvaluate.mock.calls
    .filter(([{ expressions }]) => Object.keys(expressions).some(id => id.startsWith('B')))
    .map(([{ variables }]) => variables)
}

// The page-wide signal blocks send when they changed data under the page.
let eventBus = null

function makeEventBus() {
  const handlers = {}
  return {
    on: (name, fn) => {
      ;(handlers[name] ||= []).push(fn)
      return () => (handlers[name] = handlers[name].filter(h => h !== fn))
    },
    emit: (name, payload) => (handlers[name] || []).forEach(fn => fn(payload)),
  }
}

async function mountView() {
  wrapper = mount(RecordView, {
    props: { namespace: { namespaceID: 'N1' } },
    global: {
      stubs: { teleport: true, Teleport: true },
      directives: { tooltip: {}, focus: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastWarning, toastErrorHandler: () => vi.fn() },
        $ComposeAPI: {},
        $SystemAPI: { expressionEvaluate },
        $Auth: { user: { userID: 'U1', roles: [] } },
        $eventBus: eventBus,
      },
      renderStubDefaultSlot: false,
    },
    shallow: true,
  })

  await flushPromises()
  return wrapper
}

// Mounted views keep reacting to the shared route object; leaving them alive
// would let earlier tests answer later route changes.
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

beforeEach(() => {
  eventBus = null
  route.params = { slug: 'ns', pageID: 'P1', recordID: 'R1' }
  route.query = {}
  expressionEvaluate = vi.fn(({ expressions }) =>
    Promise.resolve(Object.fromEntries(Object.keys(expressions).map(k => [k, true]))),
  )
  recordModule = {
    moduleID: 'M1',
    namespaceID: 'N1',
    fields: [{ fieldID: 'F-status', name: 'status' }],
  }
  recordStore.findByID.mockClear()
  goBack.mockClear()
  router.push.mockClear()
  toastWarning.mockClear()
  page = {
    pageID: 'P1',
    title: 'Record page',
    isRecordPage: true,
    moduleID: 'M1',
    blocks: [],
    canUpdatePage: false,
  }
  layouts = [
    {
      pageLayoutID: 'L1',
      blocks: [],
      config: { visibility: { expression: 'record.values.status == "open"', roles: [] } },
    },
  ]
})

describe('RecordView layout resolution', () => {
  it('evaluates layout conditions against the loaded record, not an empty one', async () => {
    await mountView()

    const evaluations = layoutEvaluations()
    expect(evaluations).toHaveLength(1)
    expect(evaluations[0].record).toEqual({ recordID: 'R1', values: { status: 'open' } })
  })

  it('re-evaluates when fast-swapping to another record on the same page', async () => {
    await mountView()
    expect(layoutEvaluations()).toHaveLength(1)

    // Same page, another record: this path calls loadRecord() and skips loadPage()
    route.params = { ...route.params, recordID: 'R2' }
    await flushPromises()

    const evaluations = layoutEvaluations()
    expect(evaluations).toHaveLength(2)
    expect(evaluations[1].record).toEqual({ recordID: 'R2', values: { status: 'closed' } })
  })

  it('re-evaluates when switching from view to edit', async () => {
    await mountView()
    expect(layoutEvaluations()[0].isView).toBe(true)

    route.query = { edit: '1' }
    await flushPromises()

    const evaluations = layoutEvaluations()
    expect(recordStore.findByID).toHaveBeenCalledTimes(1)
    expect(evaluations).toHaveLength(2)
    expect(evaluations[1].isEdit).toBe(true)
    expect(evaluations[1].record).toEqual({ recordID: 'R1', values: { status: 'open' } })
  })

  it('re-evaluates after the record is saved', async () => {
    await mountView()
    route.query = { edit: '1' }
    await flushPromises()

    const before = layoutEvaluations().length
    wrapper.vm.record.values.status = 'closed'
    await wrapper.vm.handleSave({ valid: true })
    await flushPromises()

    const evaluations = layoutEvaluations()
    expect(evaluations.length).toBeGreaterThan(before)
    expect(evaluations.at(-1).record.values.status).toBe('closed')
  })

  it('adopts the saved record from the response, not the one it sent', async () => {
    // The server may compute values of its own; conditions have to read those,
    // so what comes back replaces what went out.
    const returned = makeRecord('R1', { status: 'computed-by-server' })
    recordStore.update.mockResolvedValueOnce(returned)

    await mountView()
    route.query = { edit: '1' }
    await flushPromises()

    await wrapper.vm.handleSave({ valid: true })
    await flushPromises()

    // vm.record is a reactive proxy of the response, so compare what it carries
    expect(wrapper.vm.record.values.status).toBe('computed-by-server')
    expect(layoutEvaluations().at(-1).record.values.status).toBe('computed-by-server')
  })

  it('settles block visibility for a swapped-in record before revealing it', async () => {
    page.blocks = [
      {
        blockID: 'B1',
        kind: 'Content',
        meta: { visibility: { expression: 'record.values.status == "open"', roles: [] } },
      },
    ]
    layouts[0].blocks = [{ blockID: 'B1' }]
    layouts[0].config.visibility.expression = ''
    await mountView()

    let release
    recordStore.findByID.mockReturnValueOnce(
      new Promise(resolve => {
        release = () => resolve(records.R2)
      }),
    )

    route.params = { ...route.params, recordID: 'R2' }
    await flushPromises()

    // The page keeps its geometry through a swap — the blocks cover themselves
    // instead, and still hold R1 rather than showing R2 under R1's visibility
    const grid = wrapper.findComponent(Grid)
    expect(grid.exists()).toBe(true)
    expect(grid.props('loading')).toBe(true)
    expect(grid.props('record').recordID).toBe('R1')

    release()
    await flushPromises()

    expect(wrapper.findComponent(Grid).props('loading')).toBe(false)
    expect(wrapper.findComponent(Grid).props('record').recordID).toBe('R2')
    expect(blockEvaluations().at(-1).record.recordID).toBe('R2')
  })

  it('applies a mode switch only once its conditions have answered', async () => {
    page.blocks = [
      { blockID: 'B1', kind: 'Content', meta: { visibility: { expression: 'isEdit' } } },
    ]
    layouts[0].blocks = [{ blockID: 'B1' }]
    layouts[0].config.visibility.expression = ''
    await mountView()

    let release
    expressionEvaluate.mockImplementationOnce(
      () =>
        new Promise(resolve => {
          release = () => resolve({ B1: true })
        }),
    )

    route.query = { edit: '1' }
    await flushPromises()

    // The route says edit; the page is still in view mode, because the blocks a
    // mode condition governs have not answered yet
    expect(wrapper.vm.mode).toBe('view')

    release()
    await flushPromises()

    expect(wrapper.vm.mode).toBe('edit')
    expect(blockEvaluations().at(-1).isEdit).toBe(true)
  })

  describe('when no layout matches', () => {
    beforeEach(() => {
      page.blocks = [{ blockID: 'B1', kind: 'Content', meta: {} }]
      expressionEvaluate.mockImplementation(({ expressions }) =>
        Promise.resolve(Object.fromEntries(Object.keys(expressions).map(k => [k, false]))),
      )
    })

    it('leaves with a warning rather than falling back to every page block', async () => {
      await mountView()

      // The page's raw block set is what the layouts were there to narrow, so
      // showing it when none of them applied is the opposite of the intent.
      expect(wrapper.findComponent(Grid).exists()).toBe(false)
      expect(toastWarning).toHaveBeenCalledWith('notification.page.noMatchingLayout')
      // The page list, not history: going back can land on the namespace's
      // landing page, which redirects straight to the page we just left.
      expect(router.push).toHaveBeenCalledWith({ name: 'pages', params: { slug: 'ns' } })
      expect(goBack).not.toHaveBeenCalled()
    })

    it('stays put when the page simply has no layouts at all', async () => {
      layouts = []
      await mountView()

      // Nothing was narrowed, so nothing was withheld — this is an unfinished
      // page, not a viewer who was kept out of one.
      expect(goBack).not.toHaveBeenCalled()
      expect(toastWarning).not.toHaveBeenCalled()
      expect(wrapper.findComponent(Grid).exists()).toBe(false)
    })
  })

  describe("a layout's own required fields", () => {
    beforeEach(() => {
      recordModule.fields = [
        { fieldID: 'F-status', name: 'status' },
        // optional on the module — only a layout asks for it
        { fieldID: 'F-reason', name: 'reason' },
      ]
      layouts[0].config.validation = {
        requiredFields: [{ field: 'F-reason', condition: 'record.values.status == "closed"' }],
      }
    })

    it('requires the field when its condition holds', async () => {
      await mountView()

      expect(wrapper.vm.resolver().errors.reason).toBeTruthy()
    })

    it('leaves it optional when the condition does not hold', async () => {
      expressionEvaluate.mockImplementation(({ expressions }) =>
        Promise.resolve(
          Object.fromEntries(Object.keys(expressions).map(k => [k, !k.startsWith('F-')])),
        ),
      )
      await mountView()

      expect(wrapper.vm.resolver().errors.reason).toBeUndefined()
    })

    it('requires it outright when the rule carries no condition', async () => {
      layouts[0].config.validation.requiredFields = [{ field: 'F-reason', condition: '' }]
      await mountView()

      // No condition to evaluate, so nothing is asked of the server for it
      expect(wrapper.vm.resolver().errors.reason).toBeTruthy()
    })

    it('does not block the save when the condition cannot be evaluated', async () => {
      // Only the required-field batch fails: rejecting everything would stop a
      // layout matching at all, and the page would leave before ever asking.
      expressionEvaluate.mockImplementation(({ expressions }) => {
        if (Object.keys(expressions).some(k => k.startsWith('F-'))) {
          return Promise.reject(new Error('boom'))
        }
        return Promise.resolve(Object.fromEntries(Object.keys(expressions).map(k => [k, true])))
      })
      await mountView()

      // Otherwise the field is marked required with nothing to show for it
      expect(wrapper.vm.resolver().errors.reason).toBeUndefined()
    })

    it('never makes a field the module requires optional', async () => {
      recordModule.fields[1].isRequired = true
      layouts[0].config.validation.requiredFields = []
      await mountView()

      expect(wrapper.vm.resolver().errors.reason).toBeTruthy()
    })
  })

  describe('with a layout requested via ?layoutID', () => {
    beforeEach(() => {
      layouts = [
        {
          pageLayoutID: 'L1',
          blocks: [],
          config: { visibility: { expression: 'record.values.status == "open"', roles: [] } },
        },
        {
          pageLayoutID: 'L2',
          blocks: [],
          config: { visibility: { expression: 'record.values.status == "closed"', roles: [] } },
        },
      ]
      route.query = { layoutID: 'L2' }
    })

    it('opens it when its own condition passes', async () => {
      expressionEvaluate.mockImplementation(() => Promise.resolve({ L1: true, L2: true }))
      await mountView()

      expect(wrapper.vm.layout.pageLayoutID).toBe('L2')
    })

    it('falls back to the normal layout order when its condition fails', async () => {
      expressionEvaluate.mockImplementation(() => Promise.resolve({ L1: true, L2: false }))
      await mountView()

      expect(wrapper.vm.layout.pageLayoutID).toBe('L1')
    })

    it('spends the request and drops it from the URL', async () => {
      expressionEvaluate.mockImplementation(() => Promise.resolve({ L1: true, L2: true }))
      await mountView()

      // Left in place it would re-pin L2 on every later resolution, and the
      // address would keep naming a layout that need not be the one on screen.
      expect(route.query.layoutID).toBeUndefined()
      expect(wrapper.vm.layout.pageLayoutID).toBe('L2')
    })

    it('honours a new request arriving while the page stays open', async () => {
      expressionEvaluate.mockImplementation(() => Promise.resolve({ L1: true, L2: true }))
      route.query = {}
      await mountView()
      expect(wrapper.vm.layout.pageLayoutID).toBe('L1')

      // What a navigation block linking to another layout of this same page does
      route.query = { layoutID: 'L2' }
      await flushPromises()

      expect(wrapper.vm.layout.pageLayoutID).toBe('L2')
      expect(route.query.layoutID).toBeUndefined()
    })
  })

  it('leaves the layout alone but re-evaluates blocks as values are edited', async () => {
    page.blocks = [
      {
        blockID: 'B1',
        kind: 'Content',
        meta: { visibility: { expression: 'record.values.status == "open"', roles: [] } },
      },
    ]
    // Only blocks the layout places are evaluated, so it has to place this one
    layouts[0].blocks = [{ blockID: 'B1' }]
    await mountView()
    expect(layoutEvaluations()).toHaveLength(1)
    expect(blockEvaluations()).toHaveLength(1)

    wrapper.vm.record.values.status = 'closed'
    // Block visibility is debounced (300ms) so typing doesn't fire per keystroke
    await new Promise(resolve => setTimeout(resolve, 350))
    await flushPromises()

    const blocks = blockEvaluations()
    expect(blocks).toHaveLength(2)
    expect(blocks[1].record.values.status).toBe('closed')
    expect(layoutEvaluations()).toHaveLength(1)
  })

  it('builds layout blocks through PageBlockMaker so they keep their class methods', async () => {
    // A spread carries options but drops the prototype, and the block renderers
    // call methods on it (block.fetch, block.reorderViews).
    page.blocks = [{ blockID: 'B1', kind: 'RecordRevisions', options: { preload: true } }]
    layouts[0].blocks = [{ blockID: 'B1', xywh: [0, 0, 24, 20] }]

    await mountView()

    const [block] = wrapper.findComponent(Grid).props('blocks')
    expect(typeof block.fetch).toBe('function')
    expect(block.options).toEqual({ preload: true })
    expect(block.xywh).toEqual([0, 0, 24, 20])
  })

  it('does not re-evaluate while field values are edited', async () => {
    await mountView()
    expect(layoutEvaluations()).toHaveLength(1)

    wrapper.vm.record.values.status = 'closed'
    await flushPromises()

    expect(layoutEvaluations()).toHaveLength(1)
  })
})

describe('RecordView refetch-records', () => {
  it('re-reads a viewed record in place, without blanking the page', async () => {
    eventBus = makeEventBus()
    await mountView()
    expect(recordStore.findByID).toHaveBeenCalledTimes(1)

    records.R1 = makeRecord('R1', { status: 'closed' })
    const states = []
    const stop = wrapper.vm.$watch(
      () => [wrapper.vm.loading, wrapper.vm.record],
      ([loading, record]) => states.push({ loading, record }),
      { flush: 'sync' },
    )
    eventBus.emit('refetch-records')
    await flushPromises()
    stop()

    expect(recordStore.findByID).toHaveBeenCalledTimes(2)
    expect(wrapper.vm.record.values.status).toBe('closed')
    // Never the page spinner, never an emptied record: the blocks stay mounted.
    expect(states.some(s => s.loading)).toBe(false)
    expect(states.some(s => s.record === null)).toBe(false)
    records.R1 = makeRecord('R1', { status: 'open' })
  })

  it('reloads the whole page while a record is being edited', async () => {
    eventBus = makeEventBus()
    await mountView()
    route.query = { edit: '1' }
    await flushPromises()

    const states = []
    const stop = wrapper.vm.$watch(
      () => wrapper.vm.loading,
      v => states.push(v),
      { flush: 'sync' },
    )
    eventBus.emit('refetch-records')
    await flushPromises()
    stop()

    expect(states).toContain(true)
  })
})
