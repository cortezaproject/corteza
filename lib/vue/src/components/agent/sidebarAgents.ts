// Which agents the Assistant drawer offers a person.
//
// An agent appears when it is switched on and lists one of the person's roles.
// A shipped agent with no roles listed is for everyone signed in; listing roles
// narrows it. A custom agent with no roles stays out of the drawer: it is used
// from a page block, a chatbot or an automation.
// A person holding a bypass role (the super-administrator) sees every agent
// offered to anyone.
export function sidebarAgents<T extends { status?: string; meta?: any }>(
  agents: T[],
  userRoles: string[],
  bypass = false,
): T[] {
  return agents.filter(agent => {
    if (agent.status && agent.status !== 'active') return false
    const roles: string[] = Array.isArray(agent.meta?.sidebarRoles) ? agent.meta.sidebarRoles : []
    if (roles.length === 0) return !!agent.meta?.system
    return bypass || roles.some(r => userRoles.includes(r))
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
  return sidebarAgents(res?.set || [], user?.roles || [], bypass)
}
