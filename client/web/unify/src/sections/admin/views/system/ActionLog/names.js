import { ref } from 'vue'

// What an event-log entry names by ID — its actor and invoker, agent, auth
// client and project — read once each and kept for the page's lifetime. The
// IDs are historical, so a read that fails (a deleted user) leaves the ID
// showing, silently.
const KINDS = {
  user: {
    read: (api, id) => api.userRead({ userID: id }),
    name: u => u.name || u.handle || u.email,
  },
  agent: {
    read: (api, id) => api.agentRead({ agentID: id }),
    name: a => a.meta?.short || a.handle,
  },
  client: {
    read: (api, id) => api.authClientRead({ clientID: id }),
    name: c => c.meta?.name || c.handle,
  },
  project: {
    read: (api, id) => api.projectRead({ projectID: id }),
    name: p => p.meta?.short || p.handle,
  },
  role: {
    read: (api, id) => api.roleRead({ roleID: id }),
    name: r => r.name || r.handle,
  },
}

// The IDs of each kind an entry names.
export const namedIn = e => ({
  user: [e.actorID, e.invokerID, e.meta?.impersonatorID],
  agent: [e.agentID],
  client: [e.authClientID],
  project: [e.projectID],
  role: Array.isArray(e.meta?.actorRoleIDs) ? e.meta.actorRoleIDs : [],
})

const given = id => id && id !== '0'

export function useNames($SystemAPI) {
  const cache = ref(Object.fromEntries(Object.keys(KINDS).map(k => [k, new Map()])))
  const asked = new Set()

  async function resolve(entries) {
    const wanted = []
    for (const e of entries) {
      for (const [kind, ids] of Object.entries(namedIn(e))) {
        for (const id of ids) {
          const key = `${kind}:${id}`
          if (given(id) && !asked.has(key)) {
            asked.add(key)
            wanted.push([kind, id])
          }
        }
      }
    }
    if (!wanted.length) return

    const read = await Promise.all(
      wanted.map(([kind, id]) =>
        KINDS[kind]
          .read($SystemAPI, id)
          .then(r => KINDS[kind].name(r))
          .catch(() => null),
      ),
    )

    const next = Object.fromEntries(Object.entries(cache.value).map(([k, m]) => [k, new Map(m)]))
    read.forEach((name, i) => {
      if (name) next[wanted[i][0]].set(wanted[i][1], name)
    })
    cache.value = next
  }

  // name is what the page calls kind/id: its name once read, else the ID.
  function name(kind, id) {
    if (!given(id)) return ''
    return cache.value[kind].get(id) || id
  }

  return { resolve, name }
}
