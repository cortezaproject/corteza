// Which agents the Assistant drawer offers a person.
//
// An agent appears when it is switched on and lists one of the person's roles.
// A shipped agent with no roles listed is for everyone signed in; listing roles
// narrows it. A custom agent with no roles stays out of the drawer: it is used
// from a page block, a chatbot or an automation.
export function sidebarAgents<T extends { status?: string; meta?: any }>(
  agents: T[],
  userRoles: string[],
): T[] {
  return agents.filter(agent => {
    if (agent.status && agent.status !== 'active') return false
    const roles: string[] = Array.isArray(agent.meta?.sidebarRoles) ? agent.meta.sidebarRoles : []
    if (roles.length === 0) return !!agent.meta?.system
    // Role ID 2 is the super-administrator, who sees every agent offered to anyone.
    return userRoles.includes('2') || roles.some(r => userRoles.includes(r))
  })
}
