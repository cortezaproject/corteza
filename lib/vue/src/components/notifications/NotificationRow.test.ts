import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import NotificationRow from './NotificationRow.vue'

const now = new Date(2026, 10, 26, 15, 0).getTime()
const row = (props: Record<string, unknown>, slots = {}) =>
  mount(NotificationRow, {
    props: { now, ...props },
    slots,
    global: { directives: { tooltip: {} } },
  })

const mention = {
  source: 'mention',
  createdAt: new Date(now - 4 * 60_000).toISOString(),
  config: { title: 'Maja mentioned you on INC-0007', description: '@Dev can you confirm?' },
}

describe('NotificationRow', () => {
  it('wears its source, with the source and project on the line beneath', () => {
    const w = row({ notification: mention, place: 'Recruitment portal' })
    expect(w.attributes('data-source')).toBe('mention')
    expect(w.find('[data-notification-icon]').html()).toContain('pi-at')
    expect(w.find('[data-notification-title]').text()).toBe('Maja mentioned you on INC-0007')
    expect(w.find('[data-notification-description]').text()).toBe('@Dev can you confirm?')
    expect(w.find('[data-notification-when]').text()).toBe('4 minutes ago')
    expect(w.find('[data-notification-meta]').text()).toBe(
      'notifications.source.mention · Recruitment portal',
    )
  })

  it('wears the bell and is called a notification when it has no source', () => {
    const w = row({ notification: { config: { title: 'Hello' } } })
    expect(w.attributes('data-source')).toBe('none')
    expect(w.find('[data-notification-icon]').html()).toContain('pi-bell')
    expect(w.find('[data-notification-meta]').text()).toBe('notifications.source.none')
  })

  it('shows a count only for several, and a dot only while unread', () => {
    const one = row({ notification: mention })
    expect(one.find('[data-notification-count]').exists()).toBe(false)
    expect(one.find('[data-notification-dot]').classes()).toContain('invisible')
    expect(one.attributes('data-unread')).toBeUndefined()

    const many = row({ notification: mention, count: 25, unread: true })
    expect(many.find('[data-notification-count]').text()).toBe('×25')
    expect(many.find('[data-notification-dot]').classes()).toContain('bg-primary')
    expect(many.attributes('data-unread')).toBe('true')
  })

  it('puts the menu in the time’s place and keeps its clicks to itself', async () => {
    const w = row({ notification: mention }, { menu: '<button class="m">⋮</button>' })
    const corner = w.find('[data-notification-when]').element.parentElement!
    expect(corner.contains(w.find('[data-notification-menu]').element)).toBe(true)
    await w.find('.m').trigger('click')
    expect(w.emitted('open')).toBeUndefined()
    await w.trigger('click')
    expect(w.emitted('open')).toHaveLength(1)
  })

  it('compact, moves the time onto the source line and drops the rest', () => {
    const w = row({ notification: mention, compact: true })
    expect(w.find('[data-notification-when]').exists()).toBe(false)
    expect(w.find('[data-notification-description]').exists()).toBe(false)
    expect(w.find('[data-notification-dot]').exists()).toBe(false)
    expect(w.find('[data-notification-meta]').text()).toBe(
      'notifications.source.mention · 4 minutes ago',
    )
  })
})
