import { NoID } from '@planetcrust/human-js'

// Build › Agents: what an agent card states about an agent, the handles an
// agent may have, and the agent New agent creates.

// An agent's icon and hue, wherever it is shown.
export const AGENT_IDENTITY = { icon: 'pi pi-microchip-ai', hue: 'violet' }

// What the server accepts as an agent handle.
export const HANDLE_PATTERN = /^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$/

const hasID = id => !!id && String(id) !== NoID

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

export const agentName = agent => String(agent?.meta?.short || agent?.handle || '').trim()

// The provider an agent runs on: the one it names, else the instance's only
// active provider. A named provider that is not among `providers` still
// resolves, by its ID alone.
export const resolvedProvider = (agent, providers = []) => {
  const id = agent?.execution?.model?.llmProviderID
  if (hasID(id)) {
    return (
      providers.find(p => String(p.llmProviderID) === String(id)) || { llmProviderID: String(id) }
    )
  }
  return providers.length === 1 ? providers[0] : null
}

// The model an agent runs: its own, else its provider's default.
export const resolvedModel = (agent, provider) =>
  String(agent?.execution?.model?.model || provider?.config?.model || '').trim()

// What keeps an agent from being invoked, in order: `inactive`, `provider`,
// `model`. Empty when it can be invoked.
export const missingForInvocation = (agent, providers = []) => {
  const missing = []
  if (agent?.status !== 'active') missing.push('inactive')
  const provider = resolvedProvider(agent, providers)
  if (!provider) missing.push('provider')
  if (!resolvedModel(agent, provider)) missing.push('model')
  return missing
}

export const guardrailCount = agent =>
  (agent?.behavior?.guardrails || []).filter(g => String(g || '').trim()).length

// Whether any tool grant is not a refusal.
export const grantsTools = agent =>
  (agent?.access?.tools || []).some(t => t && t.permission !== 'deny')

// What a card or row says about an agent.
export const agentFacts = (agent, providers = []) => {
  const missing = missingForInvocation(agent, providers)
  return {
    name: agentName(agent),
    description: String(agent?.meta?.description || '').trim(),
    active: agent?.status === 'active',
    invocable: !missing.length,
    missing,
    guardrails: guardrailCount(agent),
    tools: grantsTools(agent),
  }
}

// The one state a card shows: `inactive`, `active`, or `needs` when it is
// active but cannot be invoked, with `needs` naming what it lacks first.
export const agentState = facts => {
  if (!facts.active) return { key: 'inactive', needs: '' }
  if (facts.invocable) return { key: 'active', needs: '' }
  return { key: 'needs', needs: facts.missing.find(m => m !== 'inactive') || '' }
}

// Agents in creation order; IDs grow with creation.
export const sortAgents = agents =>
  [...agents].sort((a, b) => {
    const [x, y] = [String(a.agentID || ''), String(b.agentID || '')]
    return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
  })

// --- handles ---------------------------------------------------------------------

export const isValidHandle = handle => HANDLE_PATTERN.test(String(handle || ''))

// A handle made from a name: lower case, dashes between words, starting with
// a letter; `fallback` when the name gives nothing.
export const slugOf = (text, fallback = 'agent') => {
  const s = folded(text)
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  if (!s) return fallback
  return isValidHandle(s) ? s : `${fallback}-${s}`
}

const handlesOf = agents => new Set(agents.map(a => folded(a.handle)).filter(Boolean))

export const handleTaken = (handle, agents = []) => handlesOf(agents).has(folded(handle))

// `base`, or `base-2`, `base-3`… — the first that no agent holds.
export const uniqueHandle = (base, agents = []) => {
  const taken = handlesOf(agents)
  let handle = base
  for (let n = 2; taken.has(folded(handle)); n++) handle = `${base}-${n}`
  return handle
}

export const nameTaken = (name, agents = []) =>
  agents.some(a => folded(agentName(a)) === folded(name))

// The smallest n ≥ 1 for which `nameOf(n)` is not an agent's name yet.
export const nextAgentNumber = (agents, nameOf) => {
  let n = 1
  while (nameTaken(nameOf(n), agents)) n++
  return n
}

// What New agent creates: an inactive agent named `name`, described by
// `description` when one is given, with a handle made from the name that no
// agent of the project holds.
export const newAgentPayload = ({
  projectID,
  name,
  description = '',
  agents = [],
  llmProviderID = '',
}) => ({
  projectID: String(projectID),
  handle: uniqueHandle(slugOf(name), agents),
  status: 'inactive',
  meta: description ? { short: name, description } : { short: name },
  ...(llmProviderID ? { execution: { model: { llmProviderID: String(llmProviderID) } } } : {}),
})
