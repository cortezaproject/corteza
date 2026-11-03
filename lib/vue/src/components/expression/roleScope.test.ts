import { describe, it, expect } from 'vitest'
import { buildRoleScope, resolvePath } from './catalog'
import { completionAt, lintExpression } from './syntax'

const found = (scope, path: string) => resolvePath(scope, path.split('.')).status === 'found'

describe('buildRoleScope', () => {
  it('reads the user, their roles and the agent on every resource type', () => {
    const scope = buildRoleScope(['corteza::compose:namespace'])
    for (const path of [
      'user.email',
      'user.handle',
      'user.name',
      'user.username',
      'user.labels',
      'user.suspended',
      'user.emailConfirmed',
      'user.kind',
      'userID',
      'memberOf',
      'agentID',
    ]) {
      expect(found(scope, path), path).toBe(true)
    }
  })

  it('gives no resource where the resource type exposes no fields', () => {
    expect(found(buildRoleScope(['corteza::compose:namespace']), 'resource')).toBe(false)
    expect(found(buildRoleScope([]), 'resource')).toBe(false)
  })

  it('gives the resource the members its types expose', () => {
    const records = buildRoleScope(['corteza::compose:record'])
    expect(found(records, 'resource.values')).toBe(true)
    expect(found(records, 'resource.ownedBy')).toBe(true)
    expect(found(records, 'resource.workflowID')).toBe(false)

    const both = buildRoleScope(['corteza::compose:record', 'corteza::automation:workflow'])
    expect(found(both, 'resource.values')).toBe(true)
    expect(found(both, 'resource.workflowID')).toBe(true)
  })

  it('accepts the expressions Corteza roles are written with', () => {
    const scope = buildRoleScope(['corteza::compose:record'])
    for (const expr of [
      'user.email == "bob@example.com"',
      'user.labels.team == "ops" && has(user.labels.tags, "vip")',
      '!user.suspended && has(memberOf, "123")',
      'resource.ownedBy == userID',
      'resource.values.status == "open"',
    ]) {
      expect(lintExpression(expr, scope, 'expr'), expr).toEqual([])
    }
  })

  it('flags a variable the role cannot read', () => {
    const scope = buildRoleScope(['corteza::compose:namespace'])
    expect(lintExpression('usr.email == "x"', scope, 'expr')).not.toEqual([])
    expect(lintExpression('resource.ownedBy == userID', scope, 'expr')).not.toEqual([])
  })

  it('completes user properties', () => {
    const scope = buildRoleScope([])
    const text = 'user.em'
    const result = completionAt(text, text.length, scope, 'expr')
    expect((result?.options || []).map(o => o.label)).toContain('email')
  })
})
