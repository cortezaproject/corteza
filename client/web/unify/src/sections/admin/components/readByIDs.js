const CHUNK = 100

// Reads resources by ID in one list request per hundred, then one read each
// for the IDs a list leaves out (another user group, a state the list hides).
// Answers in the order asked; an ID that cannot be read is left out.
async function readByIDs(ids, list, read, idOf) {
  const wanted = [...new Set((ids || []).map(String))].filter(id => id && id !== '0')
  const found = new Map()

  const chunks = []
  for (let i = 0; i < wanted.length; i += CHUNK) chunks.push(wanted.slice(i, i + CHUNK))
  const listed = await Promise.all(
    chunks.map(chunk =>
      Promise.resolve()
        .then(() => list(chunk))
        .catch(() => ({ set: [] })),
    ),
  )
  listed.forEach(res => (res?.set || []).forEach(r => found.set(String(idOf(r)), r)))

  const left = wanted.filter(id => !found.has(id))
  const single = await Promise.all(
    left.map(id =>
      Promise.resolve()
        .then(() => read(id))
        .catch(() => null),
    ),
  )
  single.forEach((r, i) => r && found.set(left[i], r))

  return wanted.filter(id => found.has(id)).map(id => found.get(id))
}

export function readUsers($SystemAPI, ids) {
  return readByIDs(
    ids,
    userID =>
      $SystemAPI.userList({ userID, incSuspended: true, incDeleted: true, limit: userID.length }),
    userID => $SystemAPI.userRead({ userID }),
    u => u.userID,
  )
}

export function readRoles($SystemAPI, ids) {
  return readByIDs(
    ids,
    roleID => $SystemAPI.roleList({ roleID, deleted: 1, archived: 1, limit: roleID.length }),
    roleID => $SystemAPI.roleRead({ roleID }),
    r => r.roleID,
  )
}
