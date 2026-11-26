import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import NotificationList from './NotificationList.vue'

const now = new Date(2026, 10, 26, 15, 0).getTime()
const hoursAgo = (h: number) => new Date(now - h * 3_600_000).toISOString()

const n = (id: string, h: number, config: Record<string, string>, extra = {}) => ({
  notificationID: id,
  kind: 'simple',
  createdAt: hoursAgo(h),
  config,
  ...extra,
})

const items = [
  n('1', 1, { title: 'INC-7 breached', link: '/desk/incidents?panel=7' }, { source: 'request' }),
  n('2', 2, { title: 'Catalogue button fired' }, { source: 'automation' }),
  n('3', 3, { title: 'Catalogue button fired' }, { source: 'automation', readAt: hoursAgo(1) }),
  n('4', 20, { title: 'Ana mentioned you' }, { kind: 'record', source: 'mention' }),
  n('5', 24 * 5, { title: 'Added as a watcher' }, { readAt: hoursAgo(90), projectID: '9' }),
]

const mountList = (props = {}) =>
  mount(NotificationList, {
    props: { items, now, places: { '9': 'Recruitment portal' }, ...props },
    global: { stubs: { Menu: true }, directives: { tooltip: {} } },
  })

const rows = (w: ReturnType<typeof mountList>) => w.findAll('[data-notification-row]')

describe('NotificationList', () => {
  it('heads the rows by day and folds notifications about one thing into one row', () => {
    const w = mountList()
    const days = w.findAll('[data-notification-day]')
    expect(days.map(d => d.attributes('data-notification-day'))).toEqual([
      'today',
      'yesterday',
      'earlier',
    ])
    expect(days[0].findAll('[data-notification-row]')).toHaveLength(2)
    expect(rows(w)[1].find('[data-notification-count]').text()).toBe('×2')
    expect(rows(w)[3].find('[data-notification-meta]').text()).toBe(
      'notifications.source.none · Recruitment portal',
    )
  })

  it('is unread while any notification it stands for is', () => {
    const w = mountList()
    expect(rows(w).map(r => r.attributes('data-unread') === 'true')).toEqual([
      true,
      true,
      true,
      false,
    ])
  })

  it('marks every unread notification of a row read and opens what it points at', async () => {
    const w = mountList()
    await rows(w)[1].trigger('click')
    expect(w.emitted('mark-read')![0]).toEqual([['2']])
    expect(w.emitted('open')).toBeUndefined()

    await rows(w)[0].trigger('click')
    expect(w.emitted('mark-read')![1]).toEqual([['1']])
    expect((w.emitted('open')![0][0] as { notificationID: string }).notificationID).toBe('1')

    await rows(w)[2].trigger('click')
    expect((w.emitted('open')![1][0] as { notificationID: string }).notificationID).toBe('4')
  })

  it('offers a row’s actions for all it stands for', async () => {
    const w = mountList()
    await rows(w)[1].find('[data-test-id="notification-menu"]').trigger('click')
    const menu = (w.vm as any).menuItems as { label: string; command: () => void }[]
    expect(menu.map(i => i.label)).toEqual([
      'notifications.markGroupAsRead',
      'notifications.deleteGroup',
    ])
    menu[1].command()
    expect(w.emitted('delete')![0]).toEqual([['2', '3']])
  })

  it('says why it is empty', () => {
    const w = mountList({ items: [], emptyText: 'No notifications from the chosen sources' })
    expect(w.find('[data-test-id="notifications-empty"]').text()).toContain('chosen sources')
  })
})
