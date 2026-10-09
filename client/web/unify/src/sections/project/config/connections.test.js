import { describe, expect, it } from 'vitest'
import {
  connectorMetaLine,
  connectorProvider,
  connectorTags,
  connectorName,
  permitCounts,
  permittedConnectors,
  reinstallPermit,
  togglePermit,
} from './connections'

const entry = (id, short, extra = {}, meta = {}) => ({
  connection: { connectionID: id, handle: `h-${id}`, meta: { short, ...meta } },
  permitted: false,
  configured: 0,
  ...extra,
})

describe('connections', () => {
  const list = [
    entry('2', 'github', { permitted: true }),
    entry('1', 'Asana'),
    entry('9', 'Old', { permitted: true, missing: true }),
  ]

  it('names a connector by its short name, else its handle', () => {
    expect(connectorName(entry('1', 'Asana'))).toBe('Asana')
    expect(connectorName(entry('1', ''))).toBe('h-1')
  })

  it('describes a connector by its description, else its tags', () => {
    expect(connectorMetaLine(entry('1', 'A', {}, { description: 'D', tags: ['x'] }))).toBe('D')
    expect(connectorMetaLine(entry('1', 'A', {}, { tags: ['x', 'y'] }))).toBe('x · y')
    expect(
      connectorMetaLine(entry('1', 'A', {}, { tags: ['task-management'] }), t => t.toUpperCase()),
    ).toBe('TASK-MANAGEMENT')
  })

  it('names the provider from its tag and leaves it out of the tags', () => {
    const gmail = entry('5', 'Gmail', {}, { tags: ['email', 'google', 'communication'] })
    expect(connectorProvider(gmail)).toBe('google')
    expect(connectorTags(gmail)).toEqual(['email', 'communication'])
    expect(connectorMetaLine(gmail)).toBe('email · communication')

    const github = entry('2', 'GitHub', {}, { tags: ['version-control'] })
    expect(connectorProvider(github)).toBe('GitHub')
    expect(connectorTags(github)).toEqual(['version-control'])
  })

  it('lists the permitted ones by name', () => {
    expect(permittedConnectors(list).map(connectorName)).toEqual(['github', 'Old'])
  })

  it('adds and removes a permit, keeping one no longer installed until it is unticked', () => {
    expect(togglePermit(list, '1', true)).toEqual(['2', '9', '1'])
    expect(togglePermit(list, '2', false)).toEqual(['9'])
    expect(togglePermit(list, '2', true)).toEqual(['2', '9'])
    expect(togglePermit(list, '9', false)).toEqual(['2'])
  })

  it('installs a missing permit again in its place', () => {
    expect(reinstallPermit(list, '9', '777')).toEqual(['2', '777'])
  })

  it('counts the permitted ones among all', () => {
    expect(permitCounts(list)).toEqual({ permitted: 2, total: 3 })
  })
})
