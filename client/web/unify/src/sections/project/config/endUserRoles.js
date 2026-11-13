// Build › End-user roles: a project version's own system roles (roles with
// its projectID) and the people who hold each. The server mints a project
// role's handle, so a new role is sent with a name and description only.

export const endUserRoleName = role => String(role?.name || role?.handle || '').trim()

const created = role => new Date(role?.createdAt || 0).getTime() || 0

// In the order they were made, so a new role lands last.
export const sortEndUserRoles = roles =>
  [...(roles || [])].sort(
    (a, b) => created(a) - created(b) || String(a.roleID).localeCompare(String(b.roleID)),
  )

export const toEndUserRole = (raw, userIDs = [], groupIDs = raw.memberGroupIDs || []) => ({
  roleID: String(raw.roleID),
  name: endUserRoleName(raw),
  handle: raw.handle || '',
  description: String(raw.meta?.description || '').trim(),
  icon: raw.meta?.icon || '',
  color: raw.meta?.color || '',
  meta: raw.meta || {},
  labels: raw.labels,
  createdAt: raw.createdAt,
  updatedAt: raw.updatedAt,
  canUpdate: !!raw.canUpdateRole,
  canDelete: !!raw.canDeleteRole,
  canManageMembers: !!raw.canManageMembersOnRole,
  userIDs: (userIDs || []).map(String),
  groupIDs: (groupIDs || []).map(String),
})

export const endUserRoleNameTaken = (name, roles = [], exceptID = '') => {
  const want = String(name || '')
    .trim()
    .toLowerCase()
  return (roles || []).some(
    r => String(r.roleID) !== String(exceptID) && endUserRoleName(r).toLowerCase() === want,
  )
}

// The first n whose `nameOf(n)` no role of the version holds.
export const nextEndUserRoleNumber = (roles, nameOf) => {
  let n = 1
  while (endUserRoleNameTaken(nameOf(n), roles)) n++
  return n
}

// A role's tile in its meta: its preset icon and colour, absent when unpicked.
const tileMeta = (icon, color) => ({ icon: icon || undefined, color: color || undefined })

export const newEndUserRolePayload = ({
  projectID,
  name,
  description = '',
  icon = '',
  color = '',
  labels,
}) => ({
  projectID: String(projectID),
  name: String(name).trim(),
  meta: { description: String(description).trim(), ...tileMeta(icon, color) },
  ...(labels ? { labels: { ...labels } } : {}),
})

// An existing role with a new name, description, tile and, when given,
// labels; the rest of its meta and its handle are sent back as they are. It
// carries the role's stamp as the server last gave it, which an overwrite
// leaves out.
export const updatedEndUserRolePayload = (
  role,
  { name, description = '', icon = '', color = '', labels },
  { overwrite } = {},
) => ({
  roleID: role.roleID,
  name: String(name).trim(),
  handle: role.handle,
  meta: {
    ...(role.meta || {}),
    description: String(description).trim(),
    ...tileMeta(icon, color),
  },
  labels: labels ? { ...labels } : role.labels,
  updatedAt: overwrite ? undefined : role.updatedAt || role.createdAt,
})

// The footer line's message key and values for these holder names.
export const heldBy = names => {
  const [a, b] = names || []
  const n = (names || []).length
  if (!n) return { key: 'nobody', values: {} }
  if (n === 1) return { key: 'heldByOne', values: { a } }
  if (n === 2) return { key: 'heldByTwo', values: { a, b } }
  return { key: 'heldByMore', values: { a, b, count: n - 2 } }
}

// People holding at least one of the roles, directly or through one of
// `groups`.
export const holderCount = (roles, groups = []) => {
  const ids = new Set((roles || []).flatMap(r => r.userIDs || []))
  for (const g of groups || []) {
    if ((roles || []).some(r => (r.groupIDs || []).includes(g.userGroupID)))
      g.memberIDs.forEach(id => ids.add(id))
  }
  return ids.size
}
