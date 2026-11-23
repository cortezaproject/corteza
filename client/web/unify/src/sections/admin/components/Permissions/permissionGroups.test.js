import { describe, it, expect } from 'vitest'
import { groupLabelKey, operationOwner, permissionCards, shortType } from './permissionGroups'

// A part's permission types as the grid holds them: { type: { any, ops } }.
const part = (prefix, types) =>
  Object.fromEntries(
    Object.entries(types).map(([short, ops]) => {
      const type = short === 'component' ? prefix : `${prefix}:${short}`
      return [type, { any: short === 'component' ? prefix : `${type}/*`, ops }]
    }),
  )

const system = part('corteza::system', {
  component: [
    'grant',
    'settings.read',
    'user.create',
    'users.search',
    'labels.search',
    'label-definition.create',
    'project-policys.search',
    'chat-room.create',
    'messaging-room.create',
    'messaging-messages.read',
  ],
  user: ['read', 'update'],
  chatbot: ['read'],
  'label-definition': ['read'],
  'project-policy': ['read'],
  'project-dpia': ['read'],
  'project-newthing': ['read'],
  widget: ['read'],
})

const card = (cards, short) => cards.find(c => c.short === short)

describe('permissionCards', () => {
  it('keeps only operations that name no type in General', () => {
    const general = card(permissionCards('system', system), 'component')
    expect(general).toMatchObject({ group: 'platform', kind: 'console:system' })
    expect(general.rows.map(r => r.op)).toEqual(['grant', 'settings.read', 'chat-room.create'])
  })

  it("draws a type's create and list operations in its own card, still on the component", () => {
    const users = card(permissionCards('system', system), 'user')
    expect(users.rows).toEqual([
      { op: 'user.create', any: 'corteza::system', source: 'component', band: 'component' },
      { op: 'users.search', any: 'corteza::system', source: 'component', band: 'component' },
      { op: 'read', any: 'corteza::system:user/*', source: 'user', band: 'each' },
      { op: 'update', any: 'corteza::system:user/*', source: 'user', band: 'each' },
    ])
  })

  it("gathers Messaging's operations into a card of their own, drawn as chat rooms", () => {
    const cards = permissionCards('system', system)
    const messaging = card(cards, 'messaging')
    expect(messaging).toMatchObject({
      group: 'interfaces',
      kind: 'system:chat-room',
      operations: true,
    })
    expect(messaging.rows).toEqual([
      { op: 'messaging-room.create', any: 'corteza::system', source: 'component', band: '' },
      { op: 'messaging-messages.read', any: 'corteza::system', source: 'component', band: '' },
    ])
    expect(messaging.type).not.toBe(card(cards, 'component').type)
  })

  it('draws no Messaging card while the part has no Messaging operations', () => {
    const plain = { ...system }
    plain['corteza::system'] = { any: 'corteza::system', ops: ['grant', 'user.create'] }
    expect(card(permissionCards('system', plain), 'messaging')).toBeUndefined()
  })

  it('leaves a card that gains no operations without bands', () => {
    const dpia = card(permissionCards('system', system), 'project-dpia')
    expect(dpia.rows).toEqual([
      { op: 'read', any: 'corteza::system:project-dpia/*', source: 'project-dpia', band: '' },
    ])
  })

  it('orders cards by heading and puts unlisted types under Projects or Other', () => {
    const cards = permissionCards('system', system)
    expect(cards.map(c => [c.group, c.short])).toEqual([
      ['platform', 'component'],
      ['access', 'user'],
      ['chatbots', 'chatbot'],
      ['data', 'label-definition'],
      ['interfaces', 'messaging'],
      ['projects', 'project-policy'],
      ['projects', 'project-dpia'],
      ['projects', 'project-newthing'],
      ['other', 'widget'],
    ])
  })

  it('draws a part without headings as General, then its types by name', () => {
    const automation = part('corteza::automation', {
      component: ['grant', 'workflow.create', 'workflows.search', 'triggers.search'],
      workflow: ['read'],
      'ng-automation': ['read'],
    })
    const cards = permissionCards('automation', automation)
    expect(cards.map(c => [c.group, c.short])).toEqual([
      ['', 'component'],
      ['', 'ng-automation'],
      ['', 'workflow'],
    ])
    expect(card(cards, 'component').rows.map(r => r.op)).toEqual(['grant', 'triggers.search'])
    expect(card(cards, 'workflow').rows.map(r => r.op)).toEqual([
      'workflow.create',
      'workflows.search',
      'read',
    ])
  })

  it('draws every operation exactly once', () => {
    const drawn = permissionCards('system', system).flatMap(c =>
      c.rows.map(r => `${r.op}@${r.any}`),
    )
    const held = Object.values(system).flatMap(({ any, ops }) => ops.map(op => `${op}@${any}`))
    expect(drawn.sort()).toEqual(held.sort())
  })
})

describe('operationOwner', () => {
  const shorts = new Set(['component', 'user', 'label-definition', 'project-policy'])

  it('reads the type from a singular or plural prefix, and from an alias', () => {
    expect(operationOwner('user.create', shorts)).toBe('user')
    expect(operationOwner('users.search', shorts)).toBe('user')
    expect(operationOwner('project-policys.search', shorts)).toBe('project-policy')
    expect(operationOwner('labels.search', shorts)).toBe('label-definition')
  })

  it('finds no owner for an operation of the part itself', () => {
    for (const op of ['grant', 'settings.read', 'chat-room.create', 'messaging-room.create'])
      expect(operationOwner(op, shorts), op).toBeNull()
  })
})

describe('helpers', () => {
  it('shortens a type and names where a heading is translated', () => {
    expect(shortType('corteza::system:user')).toBe('user')
    expect(shortType('corteza::system')).toBe('component')
    expect(groupLabelKey('access')).toBe('navigation.admin.groups.access')
    expect(groupLabelKey('platform')).toBe('permissions.ui.groups.platform')
    expect(groupLabelKey('chatbots')).toBe('permissions.ui.groups.chatbots')
  })
})
