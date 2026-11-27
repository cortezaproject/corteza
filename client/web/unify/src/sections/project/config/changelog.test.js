import { describe, expect, it } from 'vitest'
import { deltaLines, memberOf, nameOf, passes, typeOf } from './changelog'

const entry = over => ({
  resource: 'corteza::system:project-policy/12',
  action: 'create',
  description: 'created Acceptable use',
  actorID: '7',
  area: 'context.policies',
  ...over,
})

describe('change log entries', () => {
  it('reads the resource type without its prefix and IDs', () => {
    expect(typeOf(entry().resource)).toBe('system:project-policy')
    expect(typeOf('compose:module/1/2')).toBe('compose:module')
  })

  it('reads the name after the verb, never a bare ID or generated handle', () => {
    expect(nameOf(entry())).toBe('Acceptable use')
    expect(nameOf(entry({ description: 'created 517741277992583169' }))).toBe('')
    expect(nameOf(entry({ description: 'created proj_517741277990748161_tenant' }))).toBe('')
    expect(nameOf(entry({ description: 'failed: raised Careers helper' }))).toBe('Careers helper')
    expect(
      nameOf(entry({ resource: 'automation:workflow', description: 'Workflow run completed' })),
    ).toBe('')
  })

  it('lists what changed, leaving out bookkeeping and long values', () => {
    const lines = deltaLines(
      entry({
        delta: [
          { key: 'title', old: ['Draft'], new: ['Acceptable use'] },
          { key: 'updatedAt', old: [null], new: ['2026-10-12'] },
          { key: 'body', old: ['x'.repeat(200)], new: ['y'] },
        ],
      }),
    )
    expect(lines.map(l => [l.key, l.long])).toEqual([
      ['title', false],
      ['body', true],
    ])
    expect(lines[0]).toMatchObject({ before: 'Draft', after: 'Acceptable use' })
  })

  it('names a module field by its name, without IDs or keys that did not change', () => {
    const lines = deltaLines(
      entry({
        resource: 'corteza::compose:module/1/2',
        delta: [
          { key: 'fields.phone.label', old: ['Phone'], new: ['Phone number'] },
          { key: 'fields.phone.fieldID', old: ['1'], new: ['2'] },
          { key: 'fields.phone.options', old: [null], new: [null] },
          { key: 'fields.title.name', old: ['title'] },
          { key: 'fields.title.label', old: ['Title'] },
          { key: 'fields.summary.name', new: ['summary'] },
          { key: 'fields.summary.kind', new: ['String'] },
        ],
      }),
    )
    expect(lines.map(l => [l.key, l.field, l.before, l.after])).toEqual([
      ['"phone" › label', undefined, 'Phone', 'Phone number'],
      ['title', 'removed', undefined, undefined],
      ['summary', 'added', undefined, undefined],
    ])
  })

  it('names a field logged by its position through its name key', () => {
    const lines = deltaLines(
      entry({ delta: [{ key: 'fields.1.name', old: ['phone'], new: ['contactPhone'] }] }),
    )
    expect(lines[0]).toMatchObject({ key: '"contactPhone" › name', before: 'phone' })
  })

  it('reads who a membership change was about', () => {
    const added = entry({
      resource: 'corteza::system:project/1',
      action: 'addMember',
      delta: [
        { key: 'member', new: ['9'] },
        { key: 'role', new: ['builder'] },
      ],
    })
    expect(memberOf(added)).toEqual({ userID: '9', roles: ['builder'], roleName: '' })
    const joined = entry({
      resource: 'corteza::system:role/5',
      action: 'memberAdd',
      delta: [
        { key: 'member', new: ['9'] },
        { key: 'roleName', new: ['Readers'] },
      ],
    })
    expect(memberOf(joined)).toMatchObject({ userID: '9', roleName: 'Readers' })
    expect(deltaLines(joined)).toEqual([])
    expect(deltaLines(added)).toEqual([])
    expect(memberOf(entry())).toBe(null)
  })

  it('filters by section and person', () => {
    expect(passes(entry(), { area: 'context.policies' })).toBe(true)
    expect(passes(entry(), { area: 'build.dataLayer' })).toBe(false)
    expect(passes(entry(), { actor: '8' })).toBe(false)
  })
})

describe('deltaLines keys', () => {
  it('shows a resource a value names without the key prefix', () => {
    const lines = deltaLines(
      entry({
        delta: [
          {
            key: 'meta.steps.0.target',
            old: ['corteza::system:project-runtime-enforcement/9'],
            new: [null],
          },
          { key: 'resources', new: ['corteza::compose:module/1', 'corteza::compose:page/2'] },
        ],
      }),
    )
    expect(lines.map(l => [l.before, l.after])).toEqual([
      ['system:project-runtime-enforcement/9', ''],
      ['', 'compose:module/1, compose:page/2'],
    ])
  })
})
