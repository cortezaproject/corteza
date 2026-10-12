import { describe, expect, it } from 'vitest'
import { areaKey, deltaLines, nameOf, passes, typeOf } from './changelog'

const entry = over => ({
  resource: 'corteza::system:project-policy/12',
  action: 'create',
  description: 'created Acceptable use',
  actorID: '7',
  ...over,
})

describe('change log entries', () => {
  it('places each change in its console section', () => {
    expect(typeOf(entry().resource)).toBe('system:project-policy')
    expect(areaKey(entry())).toBe('context.policies')
    expect(areaKey(entry({ resource: 'corteza::compose:module/1/2' }))).toBe('build.dataLayer')
    expect(
      areaKey(entry({ resource: 'corteza::system:project/1', action: 'signGateRequest' })),
    ).toBe('setup.gates')
    expect(areaKey(entry({ resource: 'corteza::system:project/1', action: 'update' }))).toBe(
      'setup',
    )
  })

  it('reads the name after the verb, never a bare ID or generated handle', () => {
    expect(nameOf(entry())).toBe('Acceptable use')
    expect(nameOf(entry({ description: 'created 517741277992583169' }))).toBe('')
    expect(nameOf(entry({ description: 'created proj_517741277990748161_tenant' }))).toBe('')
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

  it('filters by section and person', () => {
    expect(passes(entry(), { area: 'context.policies' })).toBe(true)
    expect(passes(entry(), { area: 'build.dataLayer' })).toBe(false)
    expect(passes(entry(), { actor: '8' })).toBe(false)
  })
})
