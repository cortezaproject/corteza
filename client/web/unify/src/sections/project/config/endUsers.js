// Build › End-users: the people who hold at least one of a version's end-user
// roles, the roles each holds and the privacy-notice acceptance recorded for
// them. Who holds a role is shared by every version of the project.

const byName = (a, b) =>
  a.name.localeCompare(b.name, undefined, { sensitivity: 'base' }) || a.id.localeCompare(b.id)

// One entry per person holding a role of `roles`: `userOf(id)` names them and
// `acceptedAt(id)` is when they accepted the privacy notice, if recorded.
export const endUsersOf = (roles, userOf, acceptedAt = () => '') => {
  const people = new Map()
  for (const r of roles || []) {
    for (const id of r.userIDs || []) {
      const key = String(id)
      if (!people.has(key)) {
        const u = userOf(key) || {}
        people.set(key, {
          id: key,
          name: u.name || key,
          email: u.email || '',
          roles: [],
          acceptedAt: acceptedAt(key) || '',
        })
      }
      people.get(key).roles.push({ roleID: r.roleID, name: r.name })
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

// Privacy notices by user ID: when each accepted, for those who have.
export const acceptedByUser = notices =>
  Object.fromEntries(
    (notices || []).filter(n => n?.acceptedAt).map(n => [String(n.userID), n.acceptedAt]),
  )
