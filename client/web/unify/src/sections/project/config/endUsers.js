// Build › End-users: the people who hold at least one of a version's end-user
// roles, the roles each holds and where each stands with the project's
// privacy notice. Who holds a role, the notice and its acceptances are shared
// by every version of the project.

const byName = (a, b) =>
  a.name.localeCompare(b.name, undefined, { sensitivity: 'base' }) || a.id.localeCompare(b.id)

// One entry per person holding a role of `roles` or in one of the project's
// `groups`: `userOf(id)` names them and `privacyOf(id)` is where they stand
// with the privacy notice (privacyStatus). Each has the roles they hold
// themselves, their group, and the roles that group gives them besides.
export const endUsersOf = (roles, userOf, privacyOf = () => null, groups = []) => {
  const people = new Map()
  const person = key => {
    if (!people.has(key)) {
      const u = userOf(key) || {}
      people.set(key, {
        id: key,
        name: u.name || key,
        email: u.email || '',
        roles: [],
        group: null,
        groupRoles: [],
        privacy: privacyOf(key) || null,
      })
    }
    return people.get(key)
  }
  for (const r of roles || []) {
    for (const id of r.userIDs || []) {
      person(String(id)).roles.push({ roleID: r.roleID, name: r.name })
    }
  }
  for (const g of groups || []) {
    for (const id of g.memberIDs || []) {
      const p = person(String(id))
      p.group = { userGroupID: g.userGroupID, name: g.name }
      for (const r of roles || []) {
        if ((r.groupIDs || []).includes(g.userGroupID) && !p.roles.some(x => x.roleID === r.roleID))
          p.groupRoles.push({ roleID: r.roleID, name: r.name })
      }
    }
  }
  return [...people.values()].sort(byName)
}

// The roles to give and to take away to go from `held` to `wanted`.
export const roleChanges = (held, wanted) => {
  const from = new Set((held || []).map(String))
  const to = new Set((wanted || []).map(String))
  return {
    add: [...to].filter(id => !from.has(id)),
    remove: [...from].filter(id => !to.has(id)),
  }
}

export const isEmail = value => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(String(value || '').trim())

// Whether the add dialog can be submitted: someone picked or named, and at
// least one role.
export const addFormReady = form => {
  if (!form?.roleIDs?.length) return false
  if (form.tab === 'new') return !!String(form.name || '').trim() && isEmail(form.email)
  return !!form.user
}

// What the server takes to make a new platform user an end-user.
export const newEndUserPayload = (projectID, { name, email, roleIDs, privacyAccepted }) => ({
  projectID: String(projectID),
  name: String(name).trim(),
  email: String(email).trim(),
  roleIDs: (roleIDs || []).map(String),
  privacyNoticeAccepted: !!privacyAccepted,
})

const idOf = v => (v && v !== '0' ? String(v) : '')

// What a privacy notice tells the people it is about (GDPR Art. 13 · 14),
// by the key a version's ticked checklist stores and the point it cites.
export const NOTICE_CHECKLIST = [
  { key: 'controller', ref: '13(1)(a) · 14(1)(a)' },
  { key: 'dpo', ref: '13(1)(b)' },
  { key: 'purposes', ref: '13(1)(c)' },
  { key: 'legitimate_interests', ref: '13(1)(d)' },
  { key: 'recipients', ref: '13(1)(e)' },
  { key: 'transfers', ref: '13(1)(f)' },
  { key: 'retention', ref: '13(2)(a)' },
  { key: 'rights', ref: '13(2)(b)' },
  { key: 'withdraw_consent', ref: '13(2)(c)' },
  { key: 'complaint', ref: '13(2)(d)' },
  { key: 'requirement', ref: '13(2)(e)' },
  { key: 'automated_decisions', ref: '13(2)(f)' },
]

// keys as the checklist holds them: known ones only, in its order.
export const noticeChecklist = keys =>
  NOTICE_CHECKLIST.map(i => i.key).filter(k => (keys || []).includes(k))

// A privacy notice version as the console shows it.
export const toNoticeVersion = raw =>
  raw
    ? {
        id: String(raw.projectPrivacyNoticeVersionID),
        number: Number(raw.number) || 0,
        title: raw.title || '',
        body: raw.body || '',
        checklist: noticeChecklist(raw.meta?.checklist),
        publishedAt: raw.publishedAt || '',
        publishedBy: idOf(raw.publishedBy),
        createdBy: idOf(raw.createdBy),
        editedAt: raw.updatedAt || raw.createdAt || '',
      }
    : null

// The project's privacy notice: the current (latest published) version, the
// draft of the next one and every version, newest first.
export const toNotice = raw => ({
  current: toNoticeVersion(raw?.current),
  draft: toNoticeVersion(raw?.draft),
  versions: (raw?.versions || []).map(toNoticeVersion),
})

export const EMPTY_NOTICE = Object.freeze({ current: null, draft: null, versions: [] })

// Privacy notice acceptances by user ID, every version's, cleared ones left out.
export const acceptancesByUser = set => {
  const out = {}
  for (const n of set || []) {
    if (!n?.acceptedAt) continue
    const key = String(n.userID)
    ;(out[key] ||= []).push({
      versionID: idOf(n.versionID),
      acceptedAt: n.acceptedAt,
      method: n.method || 'recorded',
      recordedBy: idOf(n.recordedBy),
      note: n.note || '',
    })
  }
  return out
}

// Where a person stands with the notice: `state` is accepted (the current
// version), pending (a version is current and they have not accepted it) or
// none (no version is published); `current` is the current version's number
// and `last` their newest acceptance with its version `number`.
export const privacyStatus = (acceptances, notice = EMPTY_NOTICE) => {
  const numberOf = id => notice.versions.find(v => v.id === id)?.number || 0
  const list = (acceptances || []).map(a => ({ ...a, number: numberOf(a.versionID) }))
  const current = notice.current
  const ofCurrent = current ? list.find(a => a.versionID === current.id) : null
  const last =
    ofCurrent ||
    [...list].sort(
      (a, b) => b.number - a.number || String(b.acceptedAt).localeCompare(String(a.acceptedAt)),
    )[0] ||
    null
  return {
    state: !current ? 'none' : ofCurrent ? 'accepted' : 'pending',
    current: current?.number || 0,
    last,
  }
}

// Whether the person still has to accept the current notice version.
export const needsToAccept = person => person?.privacy?.state === 'pending'

// Whether the notice editor's form differs from what it opened with.
export const noticeChanged = (form, from) =>
  String(form?.title || '').trim() !== String(from?.title || '').trim() ||
  String(form?.body || '') !== String(from?.body || '') ||
  noticeChecklist(form?.checklist).join() !== noticeChecklist(from?.checklist).join()

// The items of a person's menu, in order: act as them, suspend or unsuspend
// their account, remove them from the project. `user` is their directory
// entry; `self` is whether they are the viewer, `canAct` whether acting as
// someone is available here, `canRemove` whether the viewer manages one of
// the roles they hold. Nobody suspends or acts as themselves.
export const menuItemsOf = (user, { self = false, canAct = false, canRemove = false } = {}) => {
  const u = user || {}
  const items = []
  if (!self && canAct && u.canImpersonate && !u.suspended) items.push('actAs')
  if (!self && u.suspended && u.canUnsuspend) items.push('unsuspend')
  if (!self && !u.suspended && u.canSuspend) items.push('suspend')
  if (canRemove) items.push('remove')
  return items
}
