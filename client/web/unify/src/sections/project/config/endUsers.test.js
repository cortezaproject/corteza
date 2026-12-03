import { describe, expect, it } from 'vitest'
import {
  acceptancesByUser,
  addFormReady,
  endUsersOf,
  isEmail,
  menuItemsOf,
  needsToAccept,
  newEndUserPayload,
  noticeSnapshot,
  noticeChecklist,
  noticePersonName,
  publishedLine,
  toNoticeVersion,
  NOTICE_CHECKLIST,
  privacyStatus,
  toNotice,
} from './endUsers'

const roles = [
  { roleID: '1', name: 'End user', userIDs: ['7', '8'] },
  { roleID: '2', name: 'Field agent', userIDs: ['8'] },
  { roleID: '3', name: 'Nobody', userIDs: [] },
]

const users = {
  7: { name: 'zoe', email: 'zoe@x.io' },
  8: { name: 'Ada', email: 'ada@x.io' },
}

describe('end-users', () => {
  it('lists each holder once, by name, with the roles they hold and their acceptance', () => {
    const accepted = { state: 'accepted', current: 1, last: null }
    const got = endUsersOf(
      roles,
      id => users[id],
      id => (id === '8' ? accepted : null),
    )
    expect(got).toEqual([
      {
        id: '8',
        name: 'Ada',
        email: 'ada@x.io',
        roles: [
          { roleID: '1', name: 'End user' },
          { roleID: '2', name: 'Field agent' },
        ],
        group: null,
        groupRoles: [],
        privacy: { state: 'accepted', current: 1, last: null },
      },
      {
        id: '7',
        name: 'zoe',
        email: 'zoe@x.io',
        roles: [{ roleID: '1', name: 'End user' }],
        group: null,
        groupRoles: [],
        privacy: null,
      },
    ])
  })

  it('adds the members of the project groups, with the roles their group gives apart', () => {
    const withGroup = [
      { roleID: '1', name: 'End user', userIDs: ['7'], groupIDs: [] },
      { roleID: '2', name: 'Recruiter', userIDs: [], groupIDs: ['g1'] },
    ]
    const groups = [{ userGroupID: 'g1', name: 'Hiring team', memberIDs: ['7', '9'] }]
    const got = endUsersOf(
      withGroup,
      id => users[id],
      () => null,
      groups,
    )
    expect(got.map(u => u.id)).toEqual(['9', '7'])
    expect(got.find(u => u.id === '7')).toMatchObject({
      group: { userGroupID: 'g1', name: 'Hiring team' },
      roles: [{ roleID: '1', name: 'End user' }],
      groupRoles: [{ roleID: '2', name: 'Recruiter' }],
    })
    expect(got.find(u => u.id === '9')).toMatchObject({
      roles: [],
      groupRoles: [{ roleID: '2', name: 'Recruiter' }],
    })
  })

  it('names an unknown holder by ID', () => {
    expect(endUsersOf([{ roleID: '1', name: 'R', userIDs: [9] }], () => null)[0]).toMatchObject({
      id: '9',
      name: '9',
      email: '',
    })
  })

  it('lists the people added with no access, once each', () => {
    const got = endUsersOf(
      roles,
      id => users[id],
      () => null,
      [],
      ['9', 8],
    )
    expect(got.map(u => u.id)).toEqual(['9', '8', '7'])
    expect(got.find(u => u.id === '9')).toMatchObject({
      name: '9',
      roles: [],
      group: null,
      groupRoles: [],
    })
    expect(got.find(u => u.id === '8').roles).toHaveLength(2)
  })

  it('knows an email address', () => {
    expect(isEmail(' ada@company.com ')).toBe(true)
    expect(isEmail('ada@company')).toBe(false)
    expect(isEmail('ada company.com')).toBe(false)
    expect(isEmail('')).toBe(false)
  })

  it('is ready to add once someone is picked or named, with no role needed', () => {
    expect(addFormReady({ tab: 'existing', user: { id: '1' } })).toBe(true)
    expect(addFormReady({ tab: 'existing', user: null })).toBe(false)
    expect(addFormReady({ tab: 'new', name: 'Ada', email: 'a@b.co' })).toBe(true)
    expect(addFormReady({ tab: 'new', name: ' ', email: 'a@b.co' })).toBe(false)
    expect(addFormReady({ tab: 'new', name: 'Ada', email: 'a@b' })).toBe(false)
  })

  it('sends a new user trimmed, with no roles', () => {
    expect(
      newEndUserPayload(5, {
        name: ' Ada ',
        email: ' ada@x.io ',
        privacyAccepted: 1,
      }),
    ).toEqual({
      projectID: '5',
      name: 'Ada',
      email: 'ada@x.io',
      privacyNoticeAccepted: true,
    })
  })

  describe('privacy notice', () => {
    const notice = toNotice({
      current: { projectPrivacyNoticeVersionID: '92', number: 2, title: 'N', body: 'v2' },
      draft: { projectPrivacyNoticeVersionID: '93', number: 3, title: 'N', body: 'v3' },
      versions: [
        { projectPrivacyNoticeVersionID: '93', number: 3 },
        { projectPrivacyNoticeVersionID: '92', number: 2, publishedAt: '2026-10-02T10:00:00Z' },
        { projectPrivacyNoticeVersionID: '91', number: 1, publishedAt: '2026-10-01T10:00:00Z' },
      ],
    })
    const accepted = acceptancesByUser([
      {
        userID: 7,
        versionID: '91',
        acceptedAt: '2026-10-01T11:00:00Z',
        method: 'self',
        recordedBy: 7,
      },
      {
        userID: 7,
        versionID: '92',
        acceptedAt: '2026-10-02T11:00:00Z',
        method: 'recorded',
        recordedBy: 3,
        note: 'paper',
      },
      {
        userID: 8,
        versionID: '91',
        acceptedAt: '2026-10-01T12:00:00Z',
        method: 'self',
        recordedBy: 8,
      },
      { userID: 9, versionID: '0', acceptedAt: '2026-09-01T12:00:00Z', recordedBy: 3 },
      { userID: 10, versionID: '92', acceptedAt: null },
    ])

    it('reads the current version, the draft and the history', () => {
      expect(notice.current).toMatchObject({ id: '92', number: 2, body: 'v2' })
      expect(notice.draft).toMatchObject({ id: '93', number: 3 })
      expect(notice.versions.map(v => v.number)).toEqual([3, 2, 1])
      expect(toNotice(null)).toEqual({ current: null, draft: null, versions: [] })
    })

    it('keys acceptances by user, leaving cleared ones out', () => {
      expect(Object.keys(accepted).sort()).toEqual(['7', '8', '9'])
      expect(accepted[7]).toHaveLength(2)
      expect(accepted[9][0]).toMatchObject({ versionID: '', method: 'recorded' })
    })

    it('says who accepted the current version, how, and who still has to', () => {
      expect(privacyStatus(accepted[7], notice)).toMatchObject({
        state: 'accepted',
        current: 2,
        last: { number: 2, method: 'recorded', recordedBy: '3', note: 'paper' },
      })
      const pending = privacyStatus(accepted[8], notice)
      expect(pending).toMatchObject({ state: 'pending', current: 2, last: { number: 1 } })
      expect(needsToAccept({ privacy: pending })).toBe(true)
      expect(privacyStatus(accepted[9], notice)).toMatchObject({
        state: 'pending',
        last: { number: 0 },
      })
      expect(privacyStatus(undefined, notice)).toEqual({ state: 'pending', current: 2, last: null })
    })

    it('asks nobody while no version is published', () => {
      const none = privacyStatus(accepted[8], toNotice({ draft: notice.draft }))
      expect(none.state).toBe('none')
      expect(needsToAccept({ privacy: none })).toBe(false)
    })

    it('knows when the notice editor has something to save', () => {
      const noticeChanged = (form, from) => noticeSnapshot(form) !== noticeSnapshot(from)
      const from = { title: 'Privacy notice', body: 'text' }
      expect(noticeChanged({ title: 'Privacy notice ', body: 'text' }, from)).toBe(false)
      expect(noticeChanged({ title: 'Privacy notice', body: 'text.' }, from)).toBe(true)
      const ticked = { ...from, checklist: ['rights', 'controller'] }
      expect(noticeChanged({ ...from, checklist: ['controller', 'rights'] }, ticked)).toBe(false)
      expect(noticeChanged({ ...from, checklist: ['controller'] }, ticked)).toBe(true)
    })

    it('reads the ticked checklist of a version, known keys in order', () => {
      const v = toNoticeVersion({
        projectPrivacyNoticeVersionID: '5',
        meta: { checklist: ['rights', 'gossip', 'controller'] },
      })
      expect(v.checklist).toEqual(['controller', 'rights'])
      expect(toNoticeVersion({ projectPrivacyNoticeVersionID: '6' }).checklist).toEqual([])
      expect(noticeChecklist(NOTICE_CHECKLIST.map(i => i.key))).toHaveLength(12)
    })
  })
})

describe('menuItemsOf', () => {
  const active = { canImpersonate: true, canSuspend: true, canUnsuspend: true, suspended: false }
  const all = { canAct: true, canRemove: true }

  it('offers acting as, suspending and removing someone active', () => {
    expect(menuItemsOf(active, all)).toEqual(['actAs', 'suspend', 'remove'])
  })

  it('offers unsuspending, never acting as, someone suspended', () => {
    expect(menuItemsOf({ ...active, suspended: true }, all)).toEqual(['unsuspend', 'remove'])
  })

  it('offers only what the viewer may do', () => {
    expect(menuItemsOf({ suspended: false }, all)).toEqual(['remove'])
    expect(menuItemsOf(active, { canAct: false, canRemove: false })).toEqual(['suspend'])
    expect(menuItemsOf({ ...active, canUnsuspend: false, suspended: true }, {})).toEqual([])
    expect(menuItemsOf(null, {})).toEqual([])
  })

  it('never acts as or suspends the viewer themselves', () => {
    expect(menuItemsOf(active, { ...all, self: true })).toEqual(['remove'])
  })
})

describe('naming a notice person', () => {
  const userOf = id => ({ 9: { name: 'Ada Admin' } })[id]

  it('names someone the reader can see', () => {
    expect(noticePersonName('9', userOf)).toBe('Ada Admin')
    expect(publishedLine({ publishedBy: '9' }, userOf)).toEqual({
      key: 'publishedBy',
      name: 'Ada Admin',
    })
  })

  it('leaves out someone the reader cannot see, never showing their ID', () => {
    expect(noticePersonName('525288946919014401', userOf)).toBe('')
    expect(publishedLine({ publishedBy: '525288946919014401' }, userOf)).toEqual({
      key: 'published',
      name: '',
    })
  })

  it('names nobody for a version without a publisher', () => {
    expect(noticePersonName('0', userOf)).toBe('')
    expect(publishedLine({ publishedBy: '' }, userOf).key).toBe('published')
  })
})
