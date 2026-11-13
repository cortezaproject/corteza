import { NoID } from '@planetcrust/human-js'
import { slugOf, uniqueHandle } from './agents'

// Build › Chatbots: what a chatbot card states about a chatbot, and the
// chatbot New chatbot creates.

const hasID = id => !!id && String(id) !== NoID

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

export const chatbotName = chatbot => String(chatbot?.name || chatbot?.handle || '').trim()

export const conversationSteps = chatbot =>
  (chatbot?.scenarios || []).filter(s => s?.type === 'conversation')

// The agents a chatbot's conversation steps run, each once, in step order.
export const boundAgentIDs = chatbot => [
  ...new Set(
    conversationSteps(chatbot)
      .map(s => String(s.agentID || ''))
      .filter(hasID),
  ),
]

// What keeps a chatbot from answering in a site's chat, in order:
// `disabled`, `origins`, `journey`, `agent`, `runAs`. Empty when it answers.
export const missingForChat = chatbot => {
  const missing = []
  const steps = chatbot?.scenarios || []
  const conversations = conversationSteps(chatbot)
  if (!chatbot?.enabled) missing.push('disabled')
  if (!(chatbot?.allowedOrigins || []).some(o => String(o || '').trim())) missing.push('origins')
  if (!steps.length) missing.push('journey')
  if (conversations.some(s => !hasID(s.agentID))) missing.push('agent')
  if (conversations.some(s => !hasID(s.runAs))) missing.push('runAs')
  return missing
}

const agentLabel = (id, agents) => {
  const a = agents.find(x => String(x.agentID) === id)
  return a ? String(a.meta?.short || a.handle || id).trim() : id
}

// What a card or row says about a chatbot.
export const chatbotFacts = (chatbot, agents = []) => {
  const steps = chatbot?.scenarios || []
  const missing = missingForChat(chatbot)
  return {
    name: chatbotName(chatbot),
    description: String(chatbot?.description || '').trim(),
    enabled: !!chatbot?.enabled,
    steps: steps.length,
    journey: steps.map(s => s.name || s.id).join(' → '),
    handoff: !!chatbot?.handoff?.enabled,
    agents: boundAgentIDs(chatbot).map(id => agentLabel(id, agents)),
    live: !missing.length,
    missing,
    labels: chatbot?.labels || {},
  }
}

// Chatbots in creation order; IDs grow with creation.
export const sortChatbots = chatbots =>
  [...chatbots].sort((a, b) => {
    const [x, y] = [String(a.chatbotID || ''), String(b.chatbotID || '')]
    return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
  })

// A handle made from a name; `chatbot` when the name gives nothing.
export const chatbotSlug = name => slugOf(name, 'chatbot')

export const chatbotNameTaken = (name, chatbots = []) =>
  chatbots.some(c => folded(chatbotName(c)) === folded(name))

// The smallest n ≥ 1 for which `nameOf(n)` is not a chatbot's name yet.
export const nextChatbotNumber = (chatbots, nameOf) => {
  let n = 1
  while (chatbotNameTaken(nameOf(n), chatbots)) n++
  return n
}

// What New chatbot creates: a disabled chatbot named `name`, described by
// `description` and drawn with `icon` and `color` when given, with a handle
// made from the name that no chatbot of the project holds, and its launcher
// icon shown.
export const newChatbotPayload = ({
  projectID,
  name,
  description = '',
  icon = '',
  color = '',
  chatbots = [],
}) => ({
  projectID: String(projectID),
  name,
  description,
  ...(icon ? { icon } : {}),
  ...(color ? { color } : {}),
  handle: uniqueHandle(chatbotSlug(name), chatbots),
  enabled: false,
  styling: { launcher: { iconVisible: true } },
})
