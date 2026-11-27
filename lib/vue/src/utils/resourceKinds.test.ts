import { describe, it, expect } from 'vitest'
import { RESOURCE_KINDS, plainKeys, resourceKind } from './resourceKinds'
import { CONCERN_HUES, isHue } from './hues'

describe('resourceKind', () => {
  it('reads a kind from any form of its RBAC type', () => {
    const module = { icon: 'pi pi-database', concern: 'data', hue: 'indigo' }
    expect(resourceKind('compose:module')).toEqual(module)
    expect(resourceKind('corteza::compose:module')).toEqual(module)
    expect(resourceKind('corteza::compose:module/1/2')).toEqual(module)
    expect(resourceKind('corteza::compose:module/*/*')).toEqual(module)
  })

  it('names agents and LLM providers apart', () => {
    expect(resourceKind('system:agent')?.icon).toBe('pi pi-sparkles')
    expect(resourceKind('system:llm-provider')?.icon).toBe('pi pi-microchip-ai')
  })

  it('shows an alias as the kind it belongs to', () => {
    expect(resourceKind('system:configured-connection')).toBe(RESOURCE_KINDS['system:connection'])
    expect(resourceKind('corteza::system:apigw-filter/5')).toBe(
      RESOURCE_KINDS['system:apigw-route'],
    )
  })

  it('shows sign-ins, sessions, tokens and credentials as authentication', () => {
    const auth = { icon: 'pi pi-sign-in', concern: 'access', hue: 'fuchsia' }
    expect(resourceKind('corteza::system:auth')).toEqual(auth)
    for (const type of ['auth-session', 'auth-oa2token', 'auth-confirmed-client', 'credential']) {
      expect(resourceKind(`corteza::system:${type}/1`), type).toEqual(auth)
    }
  })

  it('shows an event log type that is part of another as that one', () => {
    expect(resourceKind('corteza::compose:module-field/1/2/3')).toBe(
      RESOURCE_KINDS['compose:module'],
    )
    expect(resourceKind('corteza::compose:record-revision/1')).toBe(
      RESOURCE_KINDS['compose:record'],
    )
    expect(resourceKind('corteza::system:role-member/1')).toBe(RESOURCE_KINDS['system:role'])
    expect(resourceKind('corteza::system:project-task/1')).toBe(RESOURCE_KINDS['system:project'])
    expect(resourceKind('corteza::system:settings')).toBe(RESOURCE_KINDS['console:settings'])
  })

  it('shows chatbot session steps and handoffs as sessions, and submissions as compliance', () => {
    for (const type of ['chatbot-session-step', 'chatbot-session-handoff'])
      expect(resourceKind(`corteza::system:${type}/*`), type).toBe(
        RESOURCE_KINDS['system:chatbot-session'],
      )
    expect(resourceKind('corteza::system:project-submission/*')).toBe(
      RESOURCE_KINDS['console:compliance'],
    )
  })

  it('draws tenants as a building, among access', () => {
    expect(resourceKind('corteza::system:tenant/*')).toEqual({
      icon: 'pi pi-building',
      concern: 'access',
      hue: 'fuchsia',
    })
  })

  it('draws chatbots among interfaces and their sessions like the event log', () => {
    expect(resourceKind('system:chatbot')?.hue).toBe(resourceKind('system:application')?.hue)
    expect(resourceKind('system:chatbot-session')?.hue).toBe(
      resourceKind('console:action-log')?.hue,
    )
  })

  it('holds console destinations that list no resource', () => {
    expect(resourceKind('console:permissions')).toEqual({
      icon: 'pi pi-lock',
      concern: 'access',
      hue: 'fuchsia',
    })
  })

  it('knows nothing of an unknown, empty or inherited type', () => {
    expect(resourceKind('compose:widget')).toBeUndefined()
    expect(resourceKind('module')).toBeUndefined()
    expect(resourceKind('')).toBeUndefined()
    expect(resourceKind(undefined)).toBeUndefined()
    expect(resourceKind('toString')).toBeUndefined()
  })

  it('gives every kind and destination its own glyph and a palette hue', () => {
    const icons = Object.values(RESOURCE_KINDS).map(k => k.icon)
    expect(new Set(icons).size).toBe(icons.length)
    for (const [type, k] of Object.entries(RESOURCE_KINDS)) {
      expect(k.icon, type).toMatch(/^pi pi-[a-z-]+$/)
      expect(isHue(k.hue), type).toBe(true)
    }
  })

  it('draws a kind in the hue of its concern unless it names its own', () => {
    const own = ['compose:chart']
    for (const [type, k] of Object.entries(RESOURCE_KINDS)) {
      expect(Object.keys(CONCERN_HUES), type).toContain(k.concern)
      if (own.includes(type)) expect(k.hue, type).toBe('teal')
      else expect(k.hue, type).toBe(CONCERN_HUES[k.concern])
    }
  })
})

describe('plainKeys', () => {
  it('prints a key without its prefix, wherever it sits in the text', () => {
    expect(plainKeys('corteza::compose:module/1/2')).toBe('compose:module/1/2')
    expect(plainKeys('{"a":"corteza::system:user/1","b":["corteza::system:role/2"]}')).toBe(
      '{"a":"system:user/1","b":["system:role/2"]}',
    )
  })

  it('leaves other text alone and reads nothing as empty', () => {
    expect(plainKeys('system:auth')).toBe('system:auth')
    expect(plainKeys(undefined)).toBe('')
    expect(plainKeys(null)).toBe('')
  })
})
