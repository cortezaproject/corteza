// Build › User groups: a project's own user groups. A group belongs to the
// whole project (every version shares it), holds end users only, and gives
// its members the end-user roles it holds.

export const userGroupName = g => String(g?.meta?.short || g?.name || g?.handle || '').trim()

const created = g => new Date(g?.createdAt || 0).getTime() || 0

// In the order they were made, so a new group lands last.
export const sortUserGroups = groups =>
  [...(groups || [])].sort(
    (a, b) => created(a) - created(b) || String(a.userGroupID).localeCompare(String(b.userGroupID)),
  )

export const toUserGroup = (raw, memberIDs = []) => ({
  userGroupID: String(raw.userGroupID),
  name: userGroupName(raw),
  handle: raw.handle || '',
  description: String(raw.meta?.description || '').trim(),
  meta: raw.meta || {},
  config: raw.config || {},
  labels: raw.labels,
  createdAt: raw.createdAt,
  updatedAt: raw.updatedAt,
  canUpdate: !!raw.canUpdateUserGroup,
  canDelete: !!raw.canDeleteUserGroup,
  canManageMembers: !!raw.canManageMembersOnUserGroup,
  memberIDs: (memberIDs || []).map(String),
})

export const userGroupNameTaken = (name, groups = [], exceptID = '') => {
  const want = String(name || '')
    .trim()
    .toLowerCase()
  return (groups || []).some(
    g => String(g.userGroupID) !== String(exceptID) && g.name.toLowerCase() === want,
  )
}

// The first n whose `nameOf(n)` no group of the project holds.
export const nextUserGroupNumber = (groups, nameOf) => {
  let n = 1
  while (userGroupNameTaken(nameOf(n), groups)) n++
  return n
}

export const newUserGroupPayload = ({ projectID, name, description = '', labels }) => ({
  projectID: String(projectID),
  meta: { short: String(name).trim(), description: String(description).trim() },
  ...(labels ? { labels: { ...labels } } : {}),
})

// An existing group with a new name, description and, when given, labels;
// its handle, its place in the org tree and the rest of its meta go back as
// they are.
export const updatedUserGroupPayload = (g, { name, description = '', labels }) => ({
  userGroupID: g.userGroupID,
  handle: g.handle,
  config: g.config,
  meta: { ...(g.meta || {}), short: String(name).trim(), description: String(description).trim() },
  labels: labels ? { ...labels } : g.labels,
  updatedAt: g.updatedAt,
})

// The end-user roles a group gives its members.
export const rolesGivenBy = (roles, groupID) =>
  (roles || []).filter(r => (r.groupIDs || []).includes(String(groupID)))

// The group a person is in, of these; null when none.
export const groupOfUser = (groups, userID) =>
  (groups || []).find(g => g.memberIDs.includes(String(userID))) || null

// Everyone who holds a role: its direct holders and the members of the groups
// holding it.
export const roleHolderIDs = (role, groups) => {
  const ids = new Set((role?.userIDs || []).map(String))
  for (const g of groups || []) {
    if ((role?.groupIDs || []).includes(g.userGroupID)) g.memberIDs.forEach(id => ids.add(id))
  }
  return [...ids]
}

// The footer line's message key and values for a role held by these group
// and people names: groups first.
export const heldByAll = names => {
  const [a, b] = names || []
  const n = (names || []).length
  if (!n) return { key: 'nobody', values: {} }
  if (n === 1) return { key: 'heldByOne', values: { a } }
  if (n === 2) return { key: 'heldByTwo', values: { a, b } }
  return { key: 'heldByMore', values: { a, b, count: n - 2 } }
}
