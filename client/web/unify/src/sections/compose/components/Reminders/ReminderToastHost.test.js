import { mountWithContext } from '@planetcrust/human-test-utils'
import { components, useToastStackStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { h } from 'vue'
import { useReminderStore } from '@/sections/compose/stores/reminder'
import ReminderToastHost from './ReminderToastHost.vue'

const { CToastStack } = components

const USER = '100'
const due = (over = {}) => ({
  reminderID: '1',
  assignedTo: USER,
  remindAt: new Date(Date.now() - 60_000).toISOString(),
  payload: { title: 'Call back Acme', notes: 'Ask about the **renewal**' },
  ...over,
})

let wrapper
let api

// The reminders the API holds, which a refetch after dismiss or snooze returns.
let held = []

function mountHost() {
  held = []
  const find = id => held.find(r => r.reminderID === id)
  api = {
    reminderList: vi.fn(async () => ({ set: held.map(r => ({ ...r })) })),
    reminderDismiss: vi.fn(async ({ reminderID }) => {
      find(reminderID).dismissedAt = new Date().toISOString()
    }),
    reminderSnooze: vi.fn(async ({ reminderID, remindAt }) => {
      Object.assign(find(reminderID), { remindAt, snoozeCount: 1 })
    }),
  }
  wrapper = mountWithContext(
    { render: () => [h(ReminderToastHost), h(CToastStack)] },
    { systemAPI: api, auth: { user: { userID: USER } } },
    { attachTo: document.body },
  )
  return { store: useReminderStore(), stack: useToastStackStore() }
}

const cards = () => wrapper.findAll('[data-toast="reminder"]')

beforeEach(() => setActivePinia(createPinia()))
afterEach(() => {
  useReminderStore().dispose()
  wrapper?.unmount()
  wrapper = undefined
})

describe('ReminderToastHost', () => {
  it('shows a due reminder as a reminder card in the toast deck', async () => {
    const { store } = mountHost()
    store.handleRealtimeReminder(due())
    await flushPromises()

    expect(cards()).toHaveLength(1)
    expect(cards()[0].find('[data-toast-title]').text()).toBe('Call back Acme')
    expect(cards()[0].find('[data-test-id="reminder-notes"]').text()).toContain('renewal')
    expect(cards()[0].find('[data-test-id="reminder-open"]').exists()).toBe(false)
  })

  it('hides the reminder without dismissing it when the card is closed', async () => {
    const { store } = mountHost()
    store.handleRealtimeReminder(due())
    await flushPromises()

    await cards()[0].find('[data-toast-close]').trigger('click')
    await flushPromises()

    expect(cards()).toHaveLength(0)
    expect(store.toasts).toHaveLength(0)
    expect(store.reminders[0].dismissedAt).toBeFalsy()
    expect(api.reminderDismiss).not.toHaveBeenCalled()
  })

  it('dismisses and snoozes from the card, which then leaves the deck', async () => {
    const { store } = mountHost()
    held = [due(), due({ reminderID: '2', payload: { title: 'Send the quote' } })]
    held.forEach(r => store.handleRealtimeReminder({ ...r }))
    await flushPromises()
    expect(cards()).toHaveLength(2)

    await wrapper.find('[data-test-id="reminder-dismiss"]').trigger('click')
    await flushPromises()
    expect(api.reminderDismiss).toHaveBeenCalledWith({ reminderID: '2' })
    expect(cards()).toHaveLength(1)

    await wrapper.find('[data-test-id="reminder-snooze-5m"]').trigger('click')
    await flushPromises()
    expect(api.reminderSnooze).toHaveBeenCalledWith(expect.objectContaining({ reminderID: '1' }))
    expect(cards()).toHaveLength(0)
  })

  it('shows the record page button for a reminder linked to a record', async () => {
    const { store } = mountHost()
    store.handleRealtimeReminder(
      due({
        payload: {
          title: 'Follow up',
          link: { name: 'page.record', params: { recordID: '9' } },
        },
      }),
    )
    await flushPromises()

    expect(cards()[0].find('[data-test-id="reminder-open"]').exists()).toBe(true)
  })

  it('takes its cards out of the deck when it unmounts', async () => {
    const { store, stack } = mountHost()
    store.handleRealtimeReminder(due())
    await flushPromises()
    expect(stack.items.map(it => it.id)).toEqual(['reminder:1'])

    wrapper.unmount()
    wrapper = undefined
    expect(stack.items).toHaveLength(0)
  })
})
