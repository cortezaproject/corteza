// Which agents the drawer, the Assistant app and Home offer a person.
//
// An agent appears when it is switched on, the person may run it, and its
// offer names them: everyone signed in, one of their roles, or them. An agent
// offered to nobody stays out: it is used from a page block, a chatbot or an
// automation. A person holding a bypass role (the super-administrator) sees
// every agent offered to anyone.
export function sidebarAgents<T extends { status?: string; meta?: any; canRunAgent?: boolean }>(
  agents: T[],
  person: { userID?: string; roles?: string[] },
  bypass = false,
): T[] {
  const userRoles = person.roles || []
  return agents.filter(agent => {
    if (agent.status && agent.status !== 'active') return false
    if (agent.canRunAgent === false) return false
    const offer = agent.meta?.offer || {}
    const roles: string[] = Array.isArray(offer.roles) ? offer.roles : []
    const users: string[] = Array.isArray(offer.users) ? offer.users : []
    if (offer.everyone) return true
    if (bypass) return roles.length > 0 || users.length > 0
    return (
      roles.some(r => userRoles.includes(r)) || (!!person.userID && users.includes(person.userID))
    )
  })
}

// Whether the person holds a bypass role. Someone who may not list roles is
// taken not to.
async function holdsBypassRole(api: any, userID?: string): Promise<boolean> {
  if (!userID) return false
  try {
    const res = await api.roleList({ memberID: userID, limit: 0 })
    return (res?.set || []).some((r: any) => r.isBypass)
  } catch {
    return false
  }
}

// The agents the drawer offers the signed-in person.
export async function loadSidebarAgents(
  api: any,
  user?: { userID?: string; roles?: string[] },
): Promise<any[]> {
  const [res, bypass] = await Promise.all([
    api.agentList({ limit: 0 }),
    holdsBypassRole(api, user?.userID),
  ])
  return sidebarAgents(res?.set || [], user || {}, bypass)
}
