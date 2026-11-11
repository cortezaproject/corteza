import { mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { NoID } from '@planetcrust/human-js'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ReminderEdit from './ReminderEdit.vue'

const NOW = new Date('2026-11-11T14:00:00Z')

let wrapper

function mountEdit(reminder) {
  wrapper = mountWithContext(ReminderEdit, {}, { props: { reminder }, attachTo: document.body })
  return wrapper
}

const fresh = () => ({ reminderID: NoID, resource: 'system:user:1', payload: {} })

beforeEach(() => vi.useFakeTimers({ now: NOW, toFake: ['Date'] }))
afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  vi.useRealTimers()
})

describe('ReminderEdit', () => {
  it('names itself a new reminder, with Save in its header, and has no bottom bar', () => {
    mountEdit(fresh())
    expect(wrapper.find('[data-test-id="reminder-form-title"]').text()).toBe(
      'reminder.edit.newTitle',
    )
    const header = wrapper.find('[data-test-id="reminder-form-title"]').element.parentElement
    expect(header.querySelector('[data-test-id="button-save"]')).not.toBeNull()
    expect(header.querySelector('[data-test-id="button-back"]')).not.toBeNull()
    expect(
      wrapper.find('form').element.contains(wrapper.find('[data-test-id="button-save"]').element),
    ).toBe(false)
  })

  it('offers 30 min, 1 hour, 3 hours, 1 day and 1 week, each setting When from now', async () => {
    mountEdit({ ...fresh(), payload: { title: 'Call Acme' } })
    const labels = wrapper
      .findAll('[data-test-id="reminder-quick-times"] button')
      .map(b => b.text())
    expect(labels).toEqual([
      'reminder.quick.min30',
      'reminder.quick.hour1',
      'reminder.quick.hour3',
      'reminder.quick.day1',
      'reminder.quick.week1',
    ])

    await wrapper.find('[data-test-id="reminder-quick-hour3"]').trigger('click')
    await wrapper.find('[data-test-id="button-save"]').trigger('click')
    await flushPromises()

    const [saved] = wrapper.emitted('save').at(-1)
    expect(saved.remindAt).toBe('2026-11-11T17:00:00.000Z')
    expect(wrapper.find('[data-test-id="reminder-quick-hour3"]').attributes('aria-pressed')).toBe(
      'true',
    )
  })

  it("asks for no assignee: a reminder is always the person's own", () => {
    mountEdit(fresh())
    expect(wrapper.find('[data-test-id="select-assignee"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('reminder.edit.assigneeLabel')
  })

  it('saves nothing without a title', async () => {
    mountEdit(fresh())
    await wrapper.find('[data-test-id="button-save"]').trigger('click')
    expect(wrapper.emitted('save')).toBeUndefined()
  })

  it('names an existing reminder as one being edited, and keeps no Done box of its own', () => {
    mountEdit({ reminderID: '5', resource: 'system:user:1', payload: { title: 'x' } })
    expect(wrapper.find('[data-test-id="reminder-form-title"]').text()).toBe('reminder.edit.title')
    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(false)
  })
})
