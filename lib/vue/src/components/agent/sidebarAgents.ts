// Which agents Home's Ask and the Assistant with its drawer offer a person.
//
// An agent appears when it is switched on, the person may run it, it is
// offered in at least one of those places, and its offer names them: everyone
// signed in, one of their roles, or them. An agent offered to nobody stays
// out: it is used from a page block, a chatbot or an automation. A person
// holding a bypass role (the super-administrator) sees every agent offered to
// anyone.
// The places that ask @Human: Home's Ask, and the Assistant with its drawer.
export type AssistantPlace = 'home' | 'assistant'
export const ASSISTANT_PLACES: AssistantPlace[] = ['home', 'assistant']

// The handle of the @Human Assistant, which a place starts with unless the
// instance names another agent.
export const SHIPPED_ASSISTANT_HANDLE = 'human_assistant'

// What one place starts with: the instance's agent, and whether someone
// offered others may pick one (`assistant.home`, `assistant.chat`).
export interface AssistantPlaceSettings {
  agentID?: string
  pickDisabled?: boolean
}

// Whether an agent is offered in a place: every place but those its offer
// leaves it out of (`offer.notIn`).
export function offeredIn(agent: { meta?: any }, place: AssistantPlace): boolean {
  const notIn = agent?.meta?.offer?.notIn
  return !(Array.isArray(notIn) && notIn.includes(place))
}

// The agent a place starts with, out of the agents offered to the person: the
// instance's choice, else the shipped assistant, else the first offered there.
export function startingAgent<T extends { agentID?: any; handle?: string; meta?: any }>(
  agents: T[],
  place: AssistantPlace,
  chosenID?: string,
): T | null {
  const here = agents.filter(a => offeredIn(a, place))
  return (
    (chosenID && here.find(a => String(a.agentID) === String(chosenID))) ||
    here.find(
      a =>
        String(a.handle || '').toLowerCase() === SHIPPED_ASSISTANT_HANDLE ||
        a.meta?.system === SHIPPED_ASSISTANT_HANDLE,
    ) ||
    here[0] ||
    null
  )
}

// The agents a person may start with in a place, its starting agent first;
// only that one while the place lets nobody pick.
export function placeChoices<T extends { agentID?: any; handle?: string; meta?: any }>(
  agents: T[],
  place: AssistantPlace,
  settings: AssistantPlaceSettings = {},
): T[] {
  const start = startingAgent(agents, place, settings.agentID)
  if (!start) return []
  if (settings.pickDisabled) return [start]
  return [start, ...agents.filter(a => a !== start && offeredIn(a, place))]
}

export function sidebarAgents<T extends { status?: string; meta?: any; canRunAgent?: boolean }>(
  agents: T[],
  person: { userID?: string; roles?: string[] },
  bypass = false,
): T[] {
  const userRoles = person.roles || []
  return agents.filter(agent => {
    if (agent.status && agent.status !== 'active') return false
    if (agent.canRunAgent === false) return false
    if (!ASSISTANT_PLACES.some(place => offeredIn(agent, place))) return false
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

// The reads under way, per API client and person
const reading = new WeakMap<object, Map<string, Promise<any[]>>>()

// The agents the drawer offers the signed-in person. Callers that ask while a
// read is under way share it.
export function loadSidebarAgents(
  api: any,
  user?: { userID?: string; roles?: string[] },
): Promise<any[]> {
  const key = user?.userID || ''
  let perPerson = reading.get(api)
  if (!perPerson) reading.set(api, (perPerson = new Map()))

  let read = perPerson.get(key)
  if (!read) {
    read = Promise.all([api.agentList({ limit: 0 }), holdsBypassRole(api, user?.userID)])
      .then(([res, bypass]) => sidebarAgents(res?.set || [], user || {}, bypass))
      .finally(() => perPerson.delete(key))
    perPerson.set(key, read)
  }
  return read
}
