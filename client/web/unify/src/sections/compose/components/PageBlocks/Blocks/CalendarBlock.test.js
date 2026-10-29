import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'

const { push, pages, setNavigationIDs } = vi.hoisted(() => ({
  push: vi.fn(),
  pages: [],
  setNavigationIDs: vi.fn(),
}))

vi.stubGlobal(
  'ResizeObserver',
  class {
    observe() {}
    unobserve() {}
    disconnect() {}
  },
)

vi.mock('@planetcrust/human-vue', () => ({
  useModuleStore: () => ({ getByID: id => modules[id] || null, findByID: vi.fn() }),
  usePageStore: () => ({ set: pages }),
  useRecordStore: () => ({ setNavigationIDs }),
  localeFirstDayOfWeek: () => 1,
  components: { CLoadingState: { name: 'CLoadingState', template: '<div />' } },
}))

vi.mock('@/sections/compose/stores/reminder', () => ({
  useReminderStore: () => ({ reminders: [] }),
}))

// Stands in for FullCalendar: holds the options it is given so a test can
// click an event the way a viewer would.
vi.mock('@fullcalendar/vue3', () => ({
  default: { name: 'FullCalendar', props: ['options'], template: '<div />' },
}))
vi.mock('@fullcalendar/daygrid', () => ({ default: {} }))
vi.mock('@fullcalendar/timegrid', () => ({ default: {} }))
vi.mock('@fullcalendar/list', () => ({ default: {} }))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push, resolve: () => ({ href: '' }) }),
  useRoute: () => ({ query: {}, params: {} }),
}))

vi.mock('./PageBlock.vue', () => ({ default: { template: '<div><slot /></div>' } }))

import CalendarBlock from './CalendarBlock.vue'

function clickEvent(options, extendedProps, shown = []) {
  const w = mount(CalendarBlock, {
    props: {
      block: { options: { feeds: [], header: { hide: true }, ...options } },
      namespace: { namespaceID: '201' },
    },
    global: {
      stubs: { Button: true, ProgressSpinner: true },
      mocks: { $t: k => k },
    },
  })

  w.vm.events = shown
  const calendar = w.findComponent({ name: 'FullCalendar' })
  calendar.props('options').eventClick({
    event: { extendedProps: { moduleID: '301', recordID: '401', ...extendedProps } },
  })
}

describe('CalendarBlock opening a record from its event', () => {
  beforeEach(() => {
    push.mockClear()
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
  })

  it('opens the record in view mode by default', () => {
    clickEvent({}, { canUpdateRecord: true })
    expect(push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { pageID: '501', recordID: '401' },
    })
  })

  it('opens the record in edit mode when the block asks for it', () => {
    clickEvent({ openRecordInEditMode: true }, { canUpdateRecord: true })
    expect(push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { pageID: '501', recordID: '401' },
      query: { edit: '1' },
    })
  })

  it('opens in view mode a record the user may not update', () => {
    clickEvent({ openRecordInEditMode: true }, { canUpdateRecord: false })
    expect(push.mock.calls[0][0].query).toBeUndefined()
  })

  it('marks the modal for editing', () => {
    clickEvent(
      { openRecordInEditMode: true, eventDisplayOption: 'modal' },
      { canUpdateRecord: true },
    )
    expect(push.mock.calls[0][0].query).toEqual({ recordPageID: '501', recordID: '401', edit: '1' })
  })
})

describe('CalendarBlock previous/next navigation', () => {
  const event = (recordID, start, title, moduleID = '301') => ({
    start,
    title,
    extendedProps: { moduleID, recordID },
  })

  beforeEach(() => {
    setNavigationIDs.mockClear()
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
  })

  it('steps through the shown events of the module, earliest first, each record once', () => {
    clickEvent({}, {}, [
      event('403', '2026-11-05', 'Set up CI'),
      event('401', '2026-11-02', 'Write copy'),
      event('499', '2026-11-03', 'Other module', '399'),
      event('402', '2026-11-04', 'Design logo'),
      event('401', '2026-11-09', 'Write copy'),
      { start: '2026-11-01', title: 'Reminder', extendedProps: {} },
    ])
    expect(setNavigationIDs).toHaveBeenCalledWith(['401', '402', '403'])
  })

  it('orders events on the same day by title', () => {
    clickEvent({}, {}, [event('402', '2026-11-02', 'Beta'), event('401', '2026-11-02', 'Alpha')])
    expect(setNavigationIDs).toHaveBeenCalledWith(['401', '402'])
  })

  it('clears the navigation when the block switches it off', () => {
    clickEvent({ enableRecordPageNavigation: false }, {}, [event('401', '2026-11-02', 'One')])
    expect(setNavigationIDs).toHaveBeenCalledWith([])
  })
})
