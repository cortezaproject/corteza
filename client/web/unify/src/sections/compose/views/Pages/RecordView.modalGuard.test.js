import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { computed, reactive, toValue, ref } from 'vue'

// A record modal swaps its record by changing the URL query alone, which is no
// route leave, so the leave guard never sees it: the modal asks before its
// record is swapped or closed while it is being edited.

const { guards, ask } = vi.hoisted(() => ({ guards: {}, ask: vi.fn() }))

const route = reactive({
  name: 'page.record',
  params: { slug: 'ns', pageID: 'P1', recordID: 'R1' },
  query: {},
})

const router = { push: vi.fn(), replace: vi.fn() }
const goBack = vi.fn()

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
  onBeforeRouteLeave: fn => (guards.leave = fn),
  onBeforeRouteUpdate: fn => (guards.update = fn),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

let record

const pageStore = { getByID: () => page }
const pageLayoutStore = { getByPageID: () => layouts }
let recordModule
const moduleStore = { getByID: () => recordModule }
const recordStore = {
  paginationRecordIDs: [],
  findByID: vi.fn(() => Promise.resolve(record)),
  update: vi.fn(rec => Promise.resolve(rec)),
  create: vi.fn(rec => Promise.resolve(rec)),
  delete: vi.fn(() => Promise.resolve(true)),
  undelete: vi.fn(() => Promise.resolve(true)),
}

vi.mock('@planetcrust/human-vue', () => ({
  useLeaveConfirm: () => ({ ask }),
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
  useDeferredBusy: src => computed(() => !!toValue(src)),
  useModuleStore: () => moduleStore,
  usePageStore: () => pageStore,
  usePageLayoutStore: () => pageLayoutStore,
  useRecordStore: () => recordStore,
  useHistoryBack: () => goBack,
  components: {
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CInputDelete: { props: ['label'], template: '<div />' },
    CNotice: { name: 'CNotice', template: '<div />' },
  },
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: {
    Record: class {
      constructor(mod, opts = {}) {
        this.values = {}
        Object.assign(this, opts)
      }
      serialize() {
        return { values: this.values }
      }
    },
    PageBlockMaker: i => ({ ...i }),
  },
  validator: { IsEmpty: v => v === undefined || v === null || v === '' },
  NoID: '0',
}))

vi.mock('@/sections/compose/components/PageBlocks/Grid.vue', () => ({
  default: { props: ['blocks', 'namespace', 'page', 'record', 'loading'], template: '<div />' },
}))

import RecordView from './RecordView.vue'

let page
let layouts
let wrapper

function makeRecord(overrides = {}) {
  const rec = {
    recordID: 'R1',
    moduleID: 'M1',
    namespaceID: 'N1',
    values: { status: 'open' },
    ownedBy: 'U1',
    canUpdateRecord: true,
    canDeleteRecord: true,
    canUndeleteRecord: true,
    serialize: () => ({ recordID: 'R1' }),
    ...overrides,
  }
  rec.clone = () => makeRecord(overrides)
  return rec
}

async function mountView(props) {
  wrapper = mount(RecordView, {
    props: { namespace: { namespaceID: 'N1' }, ...props },
    global: {
      stubs: { teleport: true, Teleport: true },
      directives: { tooltip: {}, focus: {} },
      mocks: { $t: k => k },
      provide: {
        $toast: { toastSuccess: vi.fn(), toastWarning: vi.fn(), toastErrorHandler: () => vi.fn() },
        $ComposeAPI: {},
        $SystemAPI: {
          expressionEvaluate: vi.fn(({ expressions }) =>
            Promise.resolve(Object.fromEntries(Object.keys(expressions).map(k => [k, true]))),
          ),
        },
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

// Opens record R1 in a modal, in edit mode unless asked otherwise.
const openModal = ({ edit = true } = {}) => {
  route.query = { recordPageID: 'P1', recordID: 'R1', ...(edit ? { edit: '1' } : {}) }
  return mountView({ inModal: true, modalPageID: 'P1', modalRecordID: 'R1' })
}

// Waits for the snapshot the modal takes of the values it was shown with.
const settle = async () => {
  await flushPromises()
  await new Promise(resolve => setTimeout(resolve))
  await flushPromises()
}

// Opens R1 in an edited modal and changes one of its values.
const editInModal = async () => {
  await openModal()
  await settle()
  wrapper.vm.record.values.status = 'closed'
}

const from = () => ({ query: { ...route.query } })
const to = query => ({ query })

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

beforeEach(() => {
  guards.update = guards.leave = null
  ask.mockReset()
  route.params = { slug: 'ns', pageID: 'P9', recordID: undefined }
  route.query = {}
  recordModule = {
    moduleID: 'M1',
    namespaceID: 'N1',
    fields: [{ fieldID: 'F-status', name: 'status' }],
  }
  record = makeRecord()
  page = {
    pageID: 'P1',
    title: 'Record page',
    isRecordPage: true,
    moduleID: 'M1',
    blocks: [{ blockID: 'B1', kind: 'Record', xywh: [0, 0, 12, 12] }],
    canUpdatePage: false,
  }
  layouts = [{ pageLayoutID: 'L1', blocks: [{ blockID: 'B1', xywh: [0, 0, 12, 12] }], config: {} }]
})

describe('RecordView in a modal, guarding unsaved edits', () => {
  it('asks before an edited modal swaps to another record', async () => {
    await editInModal()
    ask.mockResolvedValue(false)

    const answer = await guards.update(to({ recordPageID: 'P2', recordID: '0', edit: '1' }), from())

    expect(ask).toHaveBeenCalledTimes(1)
    expect(answer).toBe(false)
  })

  it('lets the swap through when the edits are discarded', async () => {
    await editInModal()
    ask.mockResolvedValue(true)

    expect(await guards.update(to({ recordPageID: 'P2', recordID: '0' }), from())).toBe(true)
  })

  it('asks before an edited modal closes', async () => {
    await editInModal()
    ask.mockResolvedValue(false)

    expect(await guards.update(to({}), from())).toBe(false)
    expect(ask).toHaveBeenCalledTimes(1)
  })

  it('does not ask when nothing was changed', async () => {
    await openModal()
    await settle()

    await guards.update(to({ recordPageID: 'P2', recordID: '0' }), from())

    expect(ask).not.toHaveBeenCalled()
  })

  it('does not ask when an untouched new record is closed', async () => {
    route.query = { recordPageID: 'P1', recordID: '0' }
    record = makeRecord({ recordID: '0' })
    await mountView({ inModal: true, modalPageID: 'P1', modalRecordID: '0' })
    await settle()

    await guards.update(to({}), from())

    expect(ask).not.toHaveBeenCalled()
  })

  it('does not ask when the edit ends on the same record', async () => {
    await openModal()

    await guards.update(to({ recordPageID: 'P1', recordID: 'R1' }), from())

    expect(ask).not.toHaveBeenCalled()
  })

  it('does not ask in view mode, where there is nothing to lose', async () => {
    await openModal({ edit: false })

    await guards.update(to({ recordPageID: 'P2', recordID: '0' }), from())

    expect(ask).not.toHaveBeenCalled()
  })

  it('lets the swap a save makes through without asking, once', async () => {
    await editInModal()
    wrapper.vm.navigatingAfterSave = true

    expect(await guards.update(to({ recordPageID: 'P1', recordID: 'R7' }), from())).toBe(true)
    expect(ask).not.toHaveBeenCalled()

    ask.mockResolvedValue(false)
    await guards.update(to({ recordPageID: 'P2', recordID: '0' }), from())
    expect(ask).toHaveBeenCalledTimes(1)
  })

  describe('on a full record page', () => {
    const openPage = async () => {
      route.params = { slug: 'ns', pageID: 'P1', recordID: 'R1' }
      route.query = { edit: '1' }
      await mountView({})
      await settle()
    }
    const fromPage = () => ({ params: { ...route.params }, query: { ...route.query } })
    const toPage = (params, query = {}) => ({ params: { slug: 'ns', ...params }, query })

    it('asks before an edited record gives way to another record page', async () => {
      await openPage()
      wrapper.vm.record.values.status = 'closed'
      ask.mockResolvedValue(false)

      expect(await guards.update(toPage({ pageID: 'P2', recordID: '0' }), fromPage())).toBe(false)
      expect(ask).toHaveBeenCalledTimes(1)
    })

    it('does not ask when nothing was changed', async () => {
      await openPage()

      await guards.update(toPage({ pageID: 'P2', recordID: '0' }), fromPage())

      expect(ask).not.toHaveBeenCalled()
    })

    it('does not ask when a modal opens over it, the record staying put', async () => {
      await openPage()
      wrapper.vm.record.values.status = 'closed'

      await guards.update(
        toPage({ pageID: 'P1', recordID: 'R1' }, { edit: '1', recordPageID: 'P2', recordID: '0' }),
        fromPage(),
      )

      expect(ask).not.toHaveBeenCalled()
    })
  })

  it('marks the swap from a new record to its saved one as made by the save', async () => {
    route.query = { recordPageID: 'P1', recordID: '0' }
    record = makeRecord({ recordID: '0' })
    recordStore.create.mockResolvedValueOnce(makeRecord({ recordID: 'R7' }))
    await mountView({ inModal: true, modalPageID: 'P1', modalRecordID: '0' })

    await wrapper.vm.handleSave()
    await flushPromises()

    expect(router.replace).toHaveBeenCalledWith(
      expect.objectContaining({ query: expect.objectContaining({ recordID: 'R7' }) }),
    )
    expect(await guards.update(to({ recordPageID: 'P1', recordID: 'R7' }), from())).toBe(true)
    expect(ask).not.toHaveBeenCalled()
  })
})
