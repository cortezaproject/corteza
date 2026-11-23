import { describe, expect, it } from 'vitest'
import { explainGraph, ruleScope, ruleType, VERDICT, WHO, type Trace } from './explainGraph'

const res = 'corteza::compose:module/1/2'
const rule = (roleID: string, resource: string, access: string) => ({
  roleID,
  resource,
  operation: 'record.delete',
  access,
})

const deny: Trace = {
  resource: res,
  operation: 'record.delete',
  access: 'deny',
  steps: [
    {
      kind: 'common',
      outcome: 'deny',
      roles: [
        {
          roleID: '1',
          status: 'decided',
          rule: rule('1', res, 'deny'),
          outranked: [rule('1', 'corteza::compose:module/1/*', 'allow')],
        },
        {
          roleID: '2',
          status: 'outranked',
          rule: rule('2', 'corteza::compose:module/*/*', 'allow'),
        },
      ],
    },
    {
      kind: 'authenticated',
      outcome: 'not-reached',
      roles: [
        { roleID: '3', status: 'not-reached', rule: rule('3', 'corteza::compose/', 'allow') },
      ],
    },
    {
      kind: 'group',
      outcome: 'not-reached',
      groups: ['101'],
      roles: [
        { roleID: '6', groupID: '101', status: 'not-reached', rule: rule('6', res, 'allow') },
        { roleID: '8', groupID: '101', status: 'not-counted' },
      ],
    },
  ],
}

const edge = (g: ReturnType<typeof explainGraph>, from: string, to: string) =>
  g.edges.find(e => e.from === from && e.to === to)?.kind

describe('explainGraph', () => {
  it('draws the decisive path from who through the role and its rule to the verdict', () => {
    const g = explainGraph(deny)
    const role = 'role:common:0:1'
    expect(edge(g, WHO, role)).toBe('decide')
    expect(edge(g, role, `rule:${role}`)).toBe('decide')
    expect(edge(g, `rule:${role}`, VERDICT)).toBe('decide')
    expect(g.verdict.access).toBe('deny')
  })

  it("dims a role's broader rule, outranked by its more specific one", () => {
    const g = explainGraph(deny)
    const broader = g.rules.find(r => r.broader)
    expect(broader?.rule.resource).toBe('corteza::compose:module/1/*')
    expect(edge(g, 'role:common:0:1', broader!.id)).toBe('dim')
  })

  it('dims an allow a deny on another role outranked, and never links it to the verdict', () => {
    const g = explainGraph(deny)
    const role = 'role:common:0:2'
    expect(edge(g, WHO, role)).toBe('live')
    expect(edge(g, role, `rule:${role}`)).toBe('dim')
    expect(edge(g, `rule:${role}`, VERDICT)).toBeUndefined()
  })

  it('dims the steps after the decision, user groups included', () => {
    const g = explainGraph(deny)
    expect(edge(g, WHO, 'role:authenticated:0:3')).toBe('dim')
    expect(edge(g, WHO, 'role:group:101:6')).toBe('dim')
  })

  it('shows a group role that does not count without a rule', () => {
    const g = explainGraph(deny)
    expect(g.groups[2].roles.find(r => r.roleID === '8')?.status).toBe('not-counted')
    expect(g.rules.find(r => r.roleID === '8')).toBeUndefined()
  })

  it('draws a user in no group as a step of its own that decided', () => {
    const g = explainGraph({
      resource: res,
      operation: 'record.read',
      access: 'deny',
      resolution: 'not-in-group',
      steps: [{ kind: 'group', outcome: 'deny' }],
    })
    expect(g.groups[0].roles[0].notInGroup).toBe(true)
    expect(edge(g, 'role:group:none', VERDICT)).toBe('decide')
  })

  it('marks a trace on a resource with wildcards as scope and an unknown context', () => {
    expect(
      explainGraph({
        resource: 'corteza::compose:module/*/*',
        operation: 'read',
        access: 'allow',
        scope: true,
      }).verdict.scope,
    ).toBe(true)
    expect(
      explainGraph({
        resource: res,
        operation: 'read',
        access: 'inherit',
        resolution: 'unknown-context',
      }).verdict.unknown,
    ).toBe(true)
    expect(explainGraph(null).groups).toEqual([])
  })
})

describe('ruleScope and ruleType', () => {
  it('reads where a rule applies against the checked resource', () => {
    expect(ruleScope('corteza::compose/', res)).toBe('component')
    expect(ruleScope('corteza::compose:module/*/*', res)).toBe('any')
    expect(ruleScope(res, res)).toBe('this')
    expect(ruleScope('corteza::compose:module/1/*', res)).toBe('some')
    expect(ruleType('corteza::compose:module/1/*')).toBe('module')
    expect(ruleType('corteza::compose/')).toBe('')
  })
})
