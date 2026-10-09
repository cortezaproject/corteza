import { describe, expect, it } from 'vitest'
import {
  connectorMetaLine,
  connectorName,
  permitCounts,
  permittedConnectors,
  reinstallPermit,
  splitConnectors,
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

  it('splits the installed connectors from the app store ones, each by name', () => {
    const { installed, appStore } = splitConnectors([
      ...list,
      entry('8', 'notion', { installable: true }),
      entry('7', 'Airtable', { installable: true }),
    ])
    expect(installed.map(connectorName)).toEqual(['Asana', 'github', 'Old'])
    expect(appStore.map(connectorName)).toEqual(['Airtable', 'notion'])
  })

  it('counts the permitted ones among all', () => {
    expect(permitCounts(list)).toEqual({ permitted: 2, total: 3 })
  })
})
