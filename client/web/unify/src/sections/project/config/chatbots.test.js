import { describe, expect, it } from 'vitest'
import {
  boundAgentIDs,
  chatbotFacts,
  missingForChat,
  newChatbotPayload,
  nextChatbotNumber,
  sortChatbots,
} from './chatbots'

const conversation = (extra = {}) => ({
  id: 'step_2',
  name: 'Conversation',
  type: 'conversation',
  agentID: '70',
  runAs: '9',
  ...extra,
})

const live = (extra = {}) => ({
  chatbotID: '1',
  name: 'Front desk',
  handle: 'front-desk',
  enabled: true,
  allowedOrigins: ['https://example.com'],
  handoff: { enabled: true },
  scenarios: [{ id: 'step_1', name: 'Welcome', type: 'static_message' }, conversation()],
  ...extra,
})

const agents = [
  { agentID: '70', meta: { short: 'Question Agent' }, handle: 'question-agent' },
  { agentID: '71', handle: 'lookup' },
]

describe('reachability', () => {
  it('is live in chat when enabled, allowed somewhere, with a journey and every conversation bound', () => {
    expect(missingForChat(live())).toEqual([])
  })

  it('names everything missing, in order', () => {
    const c = live({
      enabled: false,
      allowedOrigins: [],
      scenarios: [conversation({ agentID: '0', runAs: undefined })],
    })
    expect(missingForChat(c)).toEqual(['disabled', 'origins', 'agent', 'runAs'])
    expect(missingForChat({ enabled: true, allowedOrigins: ['*'], scenarios: [] })).toEqual([
      'journey',
    ])
  })

  it('needs no agent from a journey without a conversation', () => {
    const c = live({ scenarios: [{ id: 'step_1', type: 'form' }] })
    expect(missingForChat(c)).toEqual([])
  })

  it('counts a blank origin as none', () => {
    expect(missingForChat(live({ allowedOrigins: [' '] }))).toEqual(['origins'])
  })
})

describe('card facts', () => {
  it('state the journey, the handoff and the agents it runs', () => {
    expect(chatbotFacts(live(), agents)).toEqual({
      name: 'Front desk',
      description: '',
      enabled: true,
      steps: 2,
      journey: 'Welcome → Conversation',
      handoff: true,
      agents: ['Question Agent'],
      live: true,
      missing: [],
      labels: {},
    })
    expect(chatbotFacts(live({ labels: { tier: '' } })).labels).toEqual({ tier: '' })
  })

  it('carry the description, trimmed', () => {
    expect(chatbotFacts(live({ description: '  Answers front-desk questions ' })).description).toBe(
      'Answers front-desk questions',
    )
  })

  it('name each bound agent once, by handle without a name, by ID when it is not listed', () => {
    const c = live({
      scenarios: [
        conversation({ id: 'a', agentID: '71' }),
        conversation({ id: 'b', agentID: '71' }),
        conversation({ id: 'c', agentID: '99' }),
      ],
    })
    expect(boundAgentIDs(c)).toEqual(['71', '99'])
    expect(chatbotFacts(c, agents).agents).toEqual(['lookup', '99'])
  })

  it('fall back to the step id, and to nothing without a journey', () => {
    const c = live({ scenarios: [{ id: 'step_1', type: 'form' }], handoff: undefined })
    expect(chatbotFacts(c).journey).toBe('step_1')
    expect(chatbotFacts(c).handoff).toBe(false)
    const empty = chatbotFacts({ name: 'Chatbot 1' })
    expect(empty.steps).toBe(0)
    expect(empty.journey).toBe('')
    expect(empty.agents).toEqual([])
    expect(empty.missing).toEqual(['disabled', 'origins', 'journey'])
  })
})

describe('New chatbot', () => {
  const nameOf = n => `Chatbot ${n}`

  it('numbers past the names taken', () => {
    expect(nextChatbotNumber([], nameOf)).toBe(1)
    expect(nextChatbotNumber([{ name: 'chatbot 1' }, { name: 'Chatbot 3' }], nameOf)).toBe(2)
  })

  it('is disabled, its handle unique in the project, its launcher icon shown', () => {
    const taken = [{ handle: 'chatbot_1' }]
    expect(newChatbotPayload({ projectID: 5, name: 'Chatbot 1', chatbots: taken })).toEqual({
      projectID: '5',
      name: 'Chatbot 1',
      description: '',
      handle: 'chatbot_1_2',
      enabled: false,
      styling: { launcher: { iconVisible: true } },
    })
  })

  it('carries the description New chatbot is given', () => {
    expect(
      newChatbotPayload({ projectID: 5, name: 'Desk', description: 'Answers front-desk questions' })
        .description,
    ).toBe('Answers front-desk questions')
  })

  it('carries the icon and colour New chatbot is given', () => {
    const made = newChatbotPayload({
      projectID: 5,
      name: 'Desk',
      icon: 'pi pi-comments',
      color: 'red',
    })
    expect([made.icon, made.color]).toEqual(['pi pi-comments', 'red'])
  })

  it('makes a handle from a name that gives none', () => {
    expect(newChatbotPayload({ projectID: '5', name: '???' }).handle).toBe('chatbot')
    expect(newChatbotPayload({ projectID: '5', name: '1st bot' }).handle).toBe('chatbot_1st_bot')
  })
})

it('sorts in creation order', () => {
  const ids = sortChatbots([{ chatbotID: '12' }, { chatbotID: '9' }, { chatbotID: '10' }]).map(
    c => c.chatbotID,
  )
  expect(ids).toEqual(['9', '10', '12'])
})
