import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CNotificationsDigest from './CNotificationsDigest.vue'
import { groupNotifications, subjectOf } from './groupNotifications'

const n = (id: string, createdAt: string, config: Record<string, string>, extra = {}) => ({
  notificationID: id,
  createdAt,
  config,
  ...extra,
})

const twoOnOneRequest = [
  n('1', '2026-11-03T12:48:13Z', {
    title: 'INC-0001 · Live Beta',
    link: '/desk/incidents?panel=9',
  }),
  n('2', '2026-11-03T12:48:37Z', {
    title: 'INC-0001 · Live Beta',
    link: '/desk/incidents?panel=9',
  }),
  n('3', '2026-10-29T10:51:37Z', { title: 'Hello' }),
  n('4', '2026-10-29T10:51:37Z', { title: 'Hello' }),
  n('5', '2026-11-04T08:00:00Z', { title: 'Approval: publish v2', link: '/desk/approvals' }),
]

const mountDigest = (props: Record<string, unknown>) =>
  mount(CNotificationsDigest, {
    props,
    global: { stubs: { Button: true, CIconTile: true } },
  })

describe('groupNotifications', () => {
  it('keys a notification by what it opens, else by its title', () => {
    expect(subjectOf(n('1', '', { title: 'A', link: '/x' }))).toBe('link:/x')
    expect(subjectOf(n('1', '', { title: 'A', recordID: '7' }))).toBe('record:7')
    expect(subjectOf(n('1', '', { title: 'A', recordID: '0', pageID: '3' }))).toBe('page:3')
    expect(subjectOf(n('1', '', { title: 'A' }))).toBe('title:A')
    expect(subjectOf(n('9', '', {}))).toBe('id:9')
  })

  it('puts notifications about one subject in one group, newest first', () => {
    const groups = groupNotifications(twoOnOneRequest)
    expect(groups.map(g => g.latest.notificationID)).toEqual(['5', '2', '3'])
    expect(groups.map(g => g.members.map(m => m.notificationID))).toEqual([
      ['5'],
      ['2', '1'],
      ['3', '4'],
    ])
  })
})

describe('CNotificationsDigest', () => {
  it('lists every unread notification on its own row unless grouped', () => {
    const w = mountDigest({ notifications: twoOnOneRequest, limit: 10 })
    expect(w.findAll('[data-test-id="notifications-digest-item"]')).toHaveLength(5)
    expect(w.find('[data-test-id="notifications-digest-count"]').exists()).toBe(false)
  })

  it('shows one row per subject with its count when grouped', () => {
    const w = mountDigest({
      notifications: twoOnOneRequest,
      grouped: true,
      limit: 10,
      countLabel: (c: number) => `${c} updates`,
    })
    const rows = w.findAll('[data-test-id="notifications-digest-item"]')
    expect(rows).toHaveLength(3)
    expect(rows[1].text()).toContain('INC-0001 · Live Beta')
    expect(rows[1].find('[data-test-id="notifications-digest-count"]').text()).toBe('2 updates')
  })

  it('hands the host every member of the group it opens', async () => {
    const w = mountDigest({ notifications: twoOnOneRequest, grouped: true })
    await w.findAll('[data-test-id="notifications-digest-item"]')[1].trigger('click')
    const [latest, members] = w.emitted('open')![0] as [
      { notificationID: string },
      { notificationID: string }[],
    ]
    expect(latest.notificationID).toBe('2')
    expect(members.map(m => m.notificationID)).toEqual(['2', '1'])
  })

  it('leaves read notifications out and drops its header when bare', () => {
    const w = mountDigest({
      notifications: [n('1', '2026-11-03T12:00:00Z', { title: 'Seen' }, { readAt: '2026-11-03' })],
      bare: true,
    })
    expect(w.find('[data-test-id="notifications-digest-see-all"]').exists()).toBe(false)
    expect(w.find('[data-test-id="notifications-digest-empty"]').exists()).toBe(true)
  })
})
