import { mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import Badge from 'primevue/badge'
import PrimeVue from 'primevue/config'
import Menu from 'primevue/menu'
import Tab from 'primevue/tab'
import TabList from 'primevue/tablist'
import TabPanel from 'primevue/tabpanel'
import TabPanels from 'primevue/tabpanels'
import Tabs from 'primevue/tabs'
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { useToastStackStore } from '@planetcrust/human-vue'
import { useReminderStore } from './store'
import ReminderManager from './ReminderManager.vue'

const USER = '100'
const HOUR = 36e5
const iso = ms => new Date(Date.now() + ms).toISOString()

const SEED = [
  { reminderID: '1', remindAt: iso(-3 * 6e4), payload: { title: 'Send the Acme renewal quote' } },
  {
    reminderID: '2',
    remindAt: iso(2 * HOUR),
    payload: {
      title: 'Follow up with Maja on a very long incident title that has to wrap, never truncate',
      notes: 'She asked for the **root cause**.',
      link: { name: 'page.record', label: 'INC-0007', params: { recordID: '7' } },
    },
  },
  {
    reminderID: '3',
    remindAt: iso(-HOUR),
    dismissedAt: iso(-5 * 6e4),
    payload: { title: 'Book the DPIA workshop room' },
  },
]

let wrapper
let api
let held

function mountManager() {
  held = SEED.map(r => ({ ...r, assignedTo: USER, payload: { ...r.payload } }))
  const find = id => held.find(r => r.reminderID === id)
  api = {
    reminderList: vi.fn(async () => ({ set: held.map(r => ({ ...r })) })),
    reminderDismiss: vi.fn(async ({ reminderID }) => {
      find(reminderID).dismissedAt = new Date().toISOString()
    }),
    reminderUndismiss: vi.fn(async ({ reminderID }) => {
      find(reminderID).dismissedAt = undefined
    }),
    reminderDelete: vi.fn(async () => ({})),
    reminderSnooze: vi.fn(async ({ reminderID, remindAt }) => {
      Object.assign(find(reminderID), { remindAt, snoozeCount: 1 })
    }),
  }
  wrapper = mountWithContext(
    ReminderManager,
    { systemAPI: api, auth: { user: { userID: USER } } },
    {
      attachTo: document.body,
      global: {
        plugins: [[PrimeVue, { unstyled: true }]],
        components: { Badge, Menu, Tabs, TabList, Tab, TabPanels, TabPanel },
      },
    },
  )
  return useReminderStore()
}

// The active tab's cards; PrimeVue keeps the other tab's panel in the DOM.
const items = () =>
  wrapper.findAll('[data-pc-name="tabpanel"][data-p-active="true"] [data-test-id="reminder-item"]')
const titles = () => items().map(i => i.find('[data-test-id="reminder-title"]').text())

beforeAll(() => {
  // PrimeVue's TabList watches its own size; jsdom has no ResizeObserver.
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
})
beforeEach(() => setActivePinia(createPinia()))
afterEach(() => {
  useReminderStore().dispose()
  wrapper?.unmount()
  wrapper = undefined
})

describe('ReminderManager', () => {
  it('lists open reminders under Upcoming, soonest first, the due one flagged', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()

    expect(titles()).toEqual([
      'Send the Acme renewal quote',
      'Follow up with Maja on a very long incident title that has to wrap, never truncate',
    ])
    expect(items()[0].attributes('data-reminder-due')).toBe('true')
    expect(items()[0].find('[data-test-id="reminder-time"]').text()).toMatch(
      /^reminder\.time\.due · /,
    )
    expect(items()[1].attributes('data-reminder-due')).toBeUndefined()
    expect(items()[1].find('[data-test-id="reminder-time"]').text()).toMatch(/^In 2 hours · /)
    expect(wrapper.find('[data-test-id="reminder-tab-upcoming"]').text()).toContain('2')
    expect(store.activeBadge).toBe(2)
  })

  it('counts open reminders up to nine, then 9+', async () => {
    const store = mountManager()
    held.push(
      ...Array.from({ length: 10 }, (_, i) => ({
        reminderID: String(10 + i),
        remindAt: iso((i + 3) * HOUR),
        assignedTo: USER,
        payload: { title: `Reminder ${i}` },
      })),
    )
    await store.fetchReminders()
    await flushPromises()

    expect(store.activeCount).toBe(12)
    expect(store.activeBadge).toBe('9+')
    expect(wrapper.find('[data-test-id="reminder-tab-upcoming"]').text()).toContain('9+')
    expect(wrapper.find('[data-test-id="reminder-tab-upcoming"]').text()).not.toContain('12')

    store.reminders = []
    expect(store.activeBadge).toBeUndefined()
  })

  it('wraps titles rather than truncating them, and names the record it is for', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()

    const title = items()[1].find('[data-test-id="reminder-title"]')
    expect(title.classes()).toContain('break-words')
    expect(title.classes()).not.toContain('truncate')
    expect(items()[1].find('[data-test-id="reminder-context"]').text()).toBe('INC-0007')
    expect(items()[0].find('[data-test-id="reminder-context"]').exists()).toBe(false)
  })

  it('moves a reminder to Done with its round check, and back again from Done', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()

    await items()[0].find('[data-test-id="reminder-done"]').trigger('click')
    await flushPromises()
    expect(api.reminderDismiss).toHaveBeenCalledWith({ reminderID: '1' })
    expect(titles()).toEqual([
      'Follow up with Maja on a very long incident title that has to wrap, never truncate',
    ])

    await wrapper.find('[data-test-id="reminder-tab-done"]').trigger('click')
    await flushPromises()
    expect(titles()).toEqual(['Send the Acme renewal quote', 'Book the DPIA workshop room'])
    expect(items()[0].find('[data-test-id="reminder-time"]').text()).toBe('reminder.time.done')

    await items()[0].find('[data-test-id="reminder-done"]').trigger('click')
    await flushPromises()
    expect(api.reminderUndismiss).toHaveBeenCalledWith({ reminderID: '1' })
  })

  it('snoozes an open reminder from its menu and says until when', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()

    await items()[0].find('[data-test-id="reminder-menu"]').trigger('click')
    await flushPromises()
    const snoozes = [...document.body.querySelectorAll('[data-test-id^="reminder-menu-snooze-"]')]
    expect(snoozes.map(el => el.dataset.testId)).toEqual([
      'reminder-menu-snooze-min5',
      'reminder-menu-snooze-min15',
      'reminder-menu-snooze-hour1',
      'reminder-menu-snooze-day1',
    ])

    document.body.querySelector('[data-test-id="reminder-menu-snooze-day1"]').click()
    await flushPromises()
    const { reminderID, remindAt } = api.reminderSnooze.mock.lastCall[0]
    expect(reminderID).toBe('1')
    expect(new Date(remindAt).getTime() - Date.now()).toBeGreaterThan(23.9 * HOUR)
    expect(useToastStackStore().items[0]).toMatchObject({
      kind: 'success',
      title: 'reminder.snooze.until',
      detail: 'Send the Acme renewal quote',
    })
  })

  it('offers no snooze for a reminder that is done', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()
    await wrapper.find('[data-test-id="reminder-tab-done"]').trigger('click')
    await flushPromises()

    await items()[0].find('[data-test-id="reminder-menu"]').trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-test-id="reminder-menu-edit"]')).not.toBeNull()
    expect(document.body.querySelector('[data-test-id^="reminder-menu-snooze-"]')).toBeNull()
  })

  it('opens the form from the header, a personal reminder off any namespace', async () => {
    const store = mountManager()
    await store.fetchReminders()
    await flushPromises()

    await wrapper.find('[data-test-id="button-add-reminder"]').trigger('click')
    await flushPromises()
    expect(store.editing.resource).toBe(`system:user:${USER}`)
    expect(wrapper.find('[data-test-id="reminder-form-title"]').text()).toBe(
      'reminder.edit.newTitle',
    )
  })

  it('shows an empty state with a New reminder button when nothing is coming up', async () => {
    const store = mountManager()
    held.length = 0
    await store.fetchReminders()
    await flushPromises()

    expect(wrapper.find('[data-test-id="reminder-empty"]').text()).toContain(
      'reminder.empty.upcoming',
    )
    await wrapper.find('[data-test-id="reminder-empty-new"]').trigger('click')
    expect(store.editing).toBeTruthy()
  })
})
