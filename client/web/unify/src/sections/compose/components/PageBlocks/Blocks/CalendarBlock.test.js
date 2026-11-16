import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

const { push, pages, setNavigationIDs, modules, observers, page } = vi.hoisted(() => ({
  push: vi.fn(),
  pages: [],
  setNavigationIDs: vi.fn(),
  modules: {},
  observers: [],
  // The system's locale and the direction the page was set to.
  page: { locale: 'en-US', direction: { value: 'ltr' } },
}))

// Keeps each observer's callback so a test can resize the block.
vi.stubGlobal(
  'ResizeObserver',
  class {
    constructor(cb) {
      observers.push(cb)
    }
    observe() {}
    unobserve() {}
    disconnect() {}
  },
)

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  // The icon list and kinds the feed identity reads, as far as these tests use them.
  ITEM_ICONS: ['pi pi-users', 'pi pi-flag'],
  RESOURCE_KINDS: {
    'system:reminder': { icon: 'pi pi-clock', hue: 'amber' },
    'compose:module': { icon: 'pi pi-database', hue: 'indigo' },
  },
  hue: name => ({ text: `text-${name}-600` }),
  isHue: name => ['blue', 'amber', 'indigo'].includes(name),
  useModuleStore: () => ({ getByID: id => modules[id] || null, findByID: vi.fn() }),
  usePageStore: () => ({ set: pages }),
  useRecordStore: () => ({ setNavigationIDs }),
  localeFirstDayOfWeek: () => 1,
  systemLocale: () => page.locale,
  usePageDirection: () => page.direction,
  useIsDark: () => ({ value: false }),
  components: {
    CLoadingState: { name: 'CLoadingState', template: '<div />' },
    CSegmented: { name: 'CSegmented', props: ['options', 'modelValue'], template: '<div />' },
    CIconTile: {
      name: 'CIconTile',
      props: ['icon', 'hue', 'tile', 'size', 'lift'],
      template: '<span />',
    },
  },
}))

vi.mock('@/reminders/store', () => ({
  useReminderStore: () => ({ reminders: [] }),
}))

// Stands in for FullCalendar: holds the options it is given so a test can
// click an event the way a viewer would, and answers the view calls.
const { calendarApi } = vi.hoisted(() => ({
  calendarApi: { view: { type: 'dayGridMonth' }, changeView: vi.fn() },
}))
vi.mock('@fullcalendar/vue3', () => ({
  default: {
    name: 'FullCalendar',
    props: ['options'],
    template: '<div />',
    methods: { getApi: () => calendarApi },
  },
}))
vi.mock('@fullcalendar/vue3/themes/forma', () => ({ default: {} }))
vi.mock('@fullcalendar/vue3/daygrid', () => ({ default: {} }))
vi.mock('@fullcalendar/vue3/timegrid', () => ({ default: {} }))
vi.mock('@fullcalendar/vue3/list', () => ({ default: {} }))
vi.mock('@fullcalendar/vue3/skeleton.css', () => ({}))
vi.mock('@fullcalendar/vue3/themes/forma/theme.css', () => ({}))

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

function mountBlock(options) {
  return mount(CalendarBlock, {
    props: {
      block: { options: { feeds: [], header: {}, ...options } },
      namespace: { namespaceID: '201' },
    },
    global: { mocks: { $t: k => k } },
  })
}

const recordFeed = (moduleID, color) => ({
  resource: 'compose:record',
  startField: 'start',
  options: { moduleID, color },
})

describe('CalendarBlock toolbar', () => {
  it('offers every enabled view and drops what the header hides', async () => {
    const w = mountBlock({ header: { hidePrevNext: true } })
    await nextTick()
    expect(
      w
        .findComponent({ name: 'CSegmented' })
        .props('options')
        .map(o => o.value),
    ).toEqual(['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'])
    expect(w.find('[data-test-id="calendar-prev"]').exists()).toBe(false)
    expect(w.find('[data-test-id="calendar-today"]').exists()).toBe(true)
  })

  it('shows no toolbar when the header is hidden', () => {
    const w = mountBlock({ header: { hide: true } })
    expect(w.find('[data-test-id="calendar-toolbar"]').exists()).toBe(false)
  })

  it('offers no view switch for a single view', () => {
    const w = mountBlock({ header: { views: ['listMonth'] } })
    expect(w.findComponent({ name: 'CSegmented' }).exists()).toBe(false)
  })
})

describe('CalendarBlock legend', () => {
  beforeEach(() => {
    modules['301'] = { name: 'Meetings' }
    modules['302'] = { name: 'Deadlines' }
  })

  it('names each feed in its colour once there are two', () => {
    const w = mountBlock({
      feeds: [
        recordFeed('301', '#3B82F6'),
        recordFeed('302', '#E56B5B'),
        { resource: 'system:reminder', options: { color: '#10B981' } },
      ],
    })
    const chips = w.findAll('[data-test-id^="calendar-legend-"]:not([data-test-id$="-all"])')
    expect(chips.map(c => c.text())).toEqual([
      'Meetings',
      'Deadlines',
      'block.calendar.reminderFeed.optionLabel',
    ])
    expect(chips[0].find('span').attributes('style')).toContain('rgb(59, 130, 246)')
  })

  it('shows no legend for a single feed', () => {
    const w = mountBlock({ feeds: [recordFeed('301', '#3B82F6')] })
    expect(w.find('[data-test-id="calendar-legend"]').exists()).toBe(false)
  })
})

describe('CalendarBlock width', () => {
  beforeEach(() => {
    observers.length = 0
    calendarApi.changeView.mockClear()
    calendarApi.view.type = 'dayGridMonth'
  })

  const resize = width => observers.at(-1)([{ contentRect: { width } }])

  it('shows the agenda while narrow and returns to the chosen view when wide again', async () => {
    mountBlock({ defaultView: 'timeGridWeek' })
    await nextTick()
    calendarApi.view.type = 'timeGridWeek'

    resize(500)
    expect(calendarApi.changeView).toHaveBeenLastCalledWith('listMonth')

    calendarApi.view.type = 'listMonth'
    resize(1200)
    expect(calendarApi.changeView).toHaveBeenLastCalledWith('timeGridWeek')
  })

  it('stays on its view when the author did not enable the agenda', async () => {
    mountBlock({ header: { views: ['dayGridMonth', 'timeGridWeek'] } })
    await nextTick()
    resize(500)
    expect(calendarApi.changeView).not.toHaveBeenCalled()
  })
})

describe('CalendarBlock events as drawn', () => {
  it('keeps the feed colour and marks a moment with no end', async () => {
    const w = mountBlock({})
    w.vm.events = [
      { id: '1', title: 'Due', color: 'rgba(229,107,91,1)', className: ['event', 'event-point'] },
      { id: '2', title: 'Sync', color: 'rgba(59,130,246,1)', className: ['event'] },
    ]
    await nextTick()
    const [due, sync] = w.findComponent({ name: 'FullCalendar' }).props('options').events
    expect(due).toMatchObject({
      color: 'rgba(229,107,91,1)',
      extendedProps: { feedColor: 'rgba(229,107,91,1)', point: true },
    })
    expect(sync.extendedProps.point).toBe(false)
  })
})

describe('CalendarBlock feed identity on events', () => {
  beforeEach(() => {
    modules['301'] = { name: 'Meetings', meta: { icon: 'pi pi-users', color: 'blue' } }
  })

  it("draws a module-following feed's events and legend chip in the module's icon and colour", async () => {
    const w = mountBlock({
      feeds: [
        { resource: 'compose:record', options: { moduleID: '301', colorSource: 'module' } },
        { resource: 'system:reminder', options: { color: '#10B981' } },
      ],
    })
    w.vm.events = [
      { id: '1', title: 'Sync', color: 'rgba(229,107,91,1)', extendedProps: { feedIndex: 0 } },
      { id: '2', title: 'Call', color: 'rgba(16,185,129,1)', extendedProps: { feedIndex: 1 } },
    ]
    await nextTick()
    const [sync, call] = w.findComponent({ name: 'FullCalendar' }).props('options').events
    expect(sync).toMatchObject({
      color: 'var(--p-blue-500)',
      extendedProps: { icon: 'pi pi-users' },
    })
    expect(call).toMatchObject({ color: 'rgba(16,185,129,1)', extendedProps: { icon: '' } })
    expect(w.findComponent({ name: 'CIconTile' }).props()).toMatchObject({
      icon: 'pi pi-users',
      hue: 'blue',
    })
    expect(sync.extendedProps.hue).toBe('blue')
  })

  it("draws an icon-only module's icon bare, and its events in the feed's colour", async () => {
    modules['302'] = { name: 'Deadlines', meta: { icon: 'pi pi-flag' } }
    const w = mountBlock({
      feeds: [
        {
          resource: 'compose:record',
          options: { moduleID: '302', color: '#E56B5B', colorSource: 'module' },
        },
        { resource: 'system:reminder', options: { color: '#10B981' } },
      ],
    })
    w.vm.events = [{ id: '1', title: 'Due', extendedProps: { feedIndex: 0 } }]
    await nextTick()
    const [due] = w.findComponent({ name: 'FullCalendar' }).props('options').events
    expect(due).toMatchObject({
      color: 'rgba(229,107,91,1)',
      extendedProps: { icon: 'pi pi-flag' },
    })
    expect(w.findComponent({ name: 'CIconTile' }).props()).toMatchObject({
      icon: 'pi pi-flag',
      hue: '',
      tile: 'bare',
      lift: false,
    })
  })
})

describe('CalendarBlock clickable events', () => {
  beforeEach(() => {
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
  })

  it('makes an event interactive only when a click opens a record page', async () => {
    const w = mountBlock({})
    w.vm.events = [
      { id: '1', title: 'Opens', extendedProps: { moduleID: '301', recordID: '401' } },
      { id: '2', title: 'No page', extendedProps: { moduleID: '399', recordID: '402' } },
      { id: '3', title: 'Reminder', extendedProps: { reminderID: '9' } },
    ]
    await nextTick()
    const shown = w.findComponent({ name: 'FullCalendar' }).props('options').events
    expect(shown.map(e => [e.interactive, e.extendedProps.clickable])).toEqual([
      [true, true],
      [false, false],
      [false, false],
    ])
  })

  it('opens nothing for an event that does not look clickable', () => {
    push.mockClear()
    clickEvent({}, { moduleID: '399' })
    expect(push).not.toHaveBeenCalled()
  })
})

describe('CalendarBlock legend filter', () => {
  const feeds = [
    { resource: 'compose:record', options: { moduleID: '301', color: '#3B82F6' } },
    { resource: 'compose:record', options: { moduleID: '302', color: '#E56B5B' } },
    { resource: 'system:reminder', options: { color: '#10B981' } },
  ]
  const ev = (id, feedIndex, extra = {}) => ({
    id,
    title: id,
    start: `2026-11-1${id}`,
    extendedProps: { feedIndex, ...extra },
  })

  async function mounted() {
    const w = mountBlock({ feeds })
    w.vm.events = [ev('1', 0), ev('2', 1), ev('3', 2), ev('4', 0)]
    await nextTick()
    return w
  }
  const shown = w =>
    w
      .findComponent({ name: 'FullCalendar' })
      .props('options')
      .events.map(e => e.id)
  const chip = (w, i) => w.find(`[data-test-id="calendar-legend-${i}"]`)

  it('shows only the picked feeds, adds more, and shows all again', async () => {
    const w = await mounted()
    expect(shown(w)).toEqual(['1', '2', '3', '4'])

    await chip(w, 0).trigger('click')
    expect(shown(w)).toEqual(['1', '4'])
    expect(chip(w, 0).attributes('aria-pressed')).toBe('true')

    await chip(w, 2).trigger('click')
    expect(shown(w)).toEqual(['1', '3', '4'])

    await chip(w, 0).trigger('click')
    expect(shown(w)).toEqual(['3'])

    await w.find('[data-test-id="calendar-legend-all"]').trigger('click')
    expect(shown(w)).toEqual(['1', '2', '3', '4'])
    expect(w.find('[data-test-id="calendar-legend-all"]').exists()).toBe(false)
  })

  describe('hover', () => {
    beforeEach(() => vi.useFakeTimers())
    afterEach(() => vi.useRealTimers())

    const dimmed = w =>
      [0, 1, 2].map(id =>
        w
          .findComponent({ name: 'FullCalendar' })
          .props('options')
          .eventClass({ event: { extendedProps: { feedIndex: id } } })
          .includes('calendar-event-dimmed'),
      )
    const settle = async (w, ms) => {
      vi.advanceTimersByTime(ms)
      await nextTick()
    }

    it("dims the other feeds' events once the pointer rests on a chip", async () => {
      const w = await mounted()
      await chip(w, 1).trigger('mouseenter')
      expect(dimmed(w)).toEqual([false, false, false])
      await settle(w, 150)
      expect(dimmed(w)).toEqual([true, false, true])
    })

    it('moves the dimming from chip to chip without lifting it in between', async () => {
      const w = await mounted()
      await chip(w, 0).trigger('mouseenter')
      await settle(w, 150)
      await chip(w, 0).trigger('mouseleave')
      await chip(w, 1).trigger('mouseenter')
      expect(dimmed(w)).toEqual([true, false, true])
      await settle(w, 500)
      expect(dimmed(w)).toEqual([true, false, true])
    })

    it('lifts the dimming once the pointer has left the legend', async () => {
      const w = await mounted()
      await chip(w, 1).trigger('mouseenter')
      await settle(w, 150)
      await chip(w, 1).trigger('mouseleave')
      expect(dimmed(w)).toEqual([true, false, true])
      await settle(w, 200)
      expect(dimmed(w)).toEqual([false, false, false])
    })

    it('ignores a pointer that only passes over a chip', async () => {
      const w = await mounted()
      await chip(w, 1).trigger('mouseenter')
      await settle(w, 50)
      await chip(w, 1).trigger('mouseleave')
      await settle(w, 500)
      expect(dimmed(w)).toEqual([false, false, false])
    })
  })

  it('steps the opened record through the shown events only', async () => {
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
    setNavigationIDs.mockClear()
    const w = mountBlock({ feeds })
    w.vm.events = [
      ev('1', 0, { moduleID: '301', recordID: '401' }),
      ev('2', 1, { moduleID: '301', recordID: '402' }),
    ]
    await nextTick()
    await chip(w, 0).trigger('click')
    w.findComponent({ name: 'FullCalendar' })
      .props('options')
      .eventClick({ event: { extendedProps: { moduleID: '301', recordID: '401' } } })
    expect(setNavigationIDs).toHaveBeenCalledWith(['401'])
  })
})

describe('CalendarBlock language', () => {
  afterEach(() => {
    page.locale = 'en-US'
    page.direction.value = 'ltr'
  })

  // `system` is the system's locale, `dir` the page's direction, `profile` the
  // profile language.
  const mountIn = (system, profile = 'en', dir = 'ltr') => {
    page.locale = system
    page.direction.value = dir
    return mount(CalendarBlock, {
      props: { block: { options: { feeds: [], header: {} } }, namespace: { namespaceID: '201' } },
      global: {
        mocks: { $t: k => k },
        provide: { $Auth: { user: { meta: { preferredLanguage: profile } } } },
      },
    })
  }
  const options = w => w.findComponent({ name: 'FullCalendar' }).props('options')

  it("takes the calendar's own words from the app's translations", () => {
    const o = options(mountIn('en'))
    expect(o.allDayText).toBe('block.calendar.allDay')
    expect(o.noEventsText).toBe('block.calendar.noEvents')
    expect(o.moreLinkText(3)).toBe('block.calendar.moreEvents')
  })

  it('formats dates in the system locale, not the profile language', () => {
    expect(options(mountIn('sl-SI', 'en')).locale).toBe('sl-SI')
  })

  it("lays the grid out in the page's direction", () => {
    expect(options(mountIn('ar', 'en', 'rtl')).direction).toBe('rtl')
    expect(options(mountIn('ar', 'en', 'ltr')).direction).toBe('ltr')
  })

  it('takes no direction of its own, so the page decides it', () => {
    expect(mountIn('ar', 'en', 'rtl').find('.calendar-container').attributes('dir')).toBeUndefined()
  })
})
