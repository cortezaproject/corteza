import { describe, expect, it } from 'vitest'
import {
  appRoute,
  chainNamespaceIDs,
  customAppFacts,
  customAppUpdatePayload,
  declaredModules,
  linkableApps,
  newCustomAppPayload,
  nextCustomAppNumber,
  sortCustomApps,
} from './customApps'

const app = (id, extra = {}) => ({
  applicationID: id,
  name: `App ${id}`,
  unify: { kind: 'custom' },
  ...extra,
})

describe('what a custom app card states', () => {
  const modules = [
    { moduleID: '20', handle: 'tickets', name: 'Tickets' },
    { moduleID: '21', handle: 'agents', name: 'Agents' },
  ]

  it('names the declared modules in order, marks the ones it changes, keeps unknown handles', () => {
    const a = app('1', {
      sourceMeta: {
        modules: ['tickets', 'gone'],
        writes: ['tickets'],
        moduleIDs: { tickets: '20', gone: '99' },
      },
    })
    expect(declaredModules(a, modules)).toEqual([
      { handle: 'tickets', name: 'Tickets', writes: true, known: true },
      { handle: 'gone', name: 'gone', writes: false, known: false },
    ])
  })

  it('prefers the launcher label, and the source change time', () => {
    const facts = customAppFacts(
      app('1', {
        enabled: true,
        unify: { kind: 'custom', name: 'Board' },
        updatedAt: '2026-01-02T00:00:00Z',
        sourceMeta: { size: 10, updatedAt: '2026-01-03T00:00:00Z' },
      }),
    )
    expect(facts).toMatchObject({
      name: 'Board',
      enabled: true,
      modules: [],
      hasSource: true,
      updatedAt: '2026-01-03T00:00:00Z',
    })
    expect(customAppFacts(app('2')).updatedAt).toBe('')
  })

  it('sorts by name, then ID', () => {
    expect(
      sortCustomApps([
        app('3', { name: 'b' }),
        app('2', { name: 'a' }),
        app('1', { name: 'a' }),
      ]).map(a => a.applicationID),
    ).toEqual(['1', '2', '3'])
  })

  it('opens in the app view', () => {
    expect(appRoute({ applicationID: 5 })).toEqual({ name: 'app', params: { applicationID: '5' } })
  })
})

describe('which custom apps a version can link', () => {
  const all = [
    app('1', { sourceMeta: { namespaceID: '10' } }),
    app('2', { sourceMeta: { namespaceID: '11' } }),
    app('3', { sourceMeta: { namespaceID: '99' } }),
    app('4'),
    app('5', { projectID: '7', sourceMeta: { namespaceID: '10' } }),
    app('6', { deletedAt: '2026-01-01', sourceMeta: { namespaceID: '10' } }),
    { applicationID: '7', name: 'Section', unify: { kind: 'section' } },
    app('8', { projectID: '0', sourceMeta: { namespaceID: '0' } }),
  ]

  it('lists live custom apps in no project reading the chain or no data', () => {
    expect(linkableApps(all, ['10', '11']).map(a => a.applicationID)).toEqual(['1', '2', '4', '8'])
  })

  it('collects every version namespace once', () => {
    expect(
      chainNamespaceIDs([
        { config: { namespaceID: '10' } },
        { config: { namespaceID: '11' } },
        { config: { namespaceID: '10' } },
        { config: {} },
      ]),
    ).toEqual(['10', '11'])
  })
})

describe('what New app creates', () => {
  const nameOf = n => `App ${n}`

  it('takes the lowest number no app is called, by launcher label, ignoring case', () => {
    expect(nextCustomAppNumber([], nameOf)).toBe(1)
    const apps = [app('1', { name: 'x', unify: { kind: 'custom', name: 'app 1' } }), app('3')]
    expect(nextCustomAppNumber(apps, nameOf)).toBe(2)
  })

  it('is an enabled, listed custom app in the version, with one name', () => {
    expect(newCustomAppPayload({ projectID: 42, name: 'App 2' })).toEqual({
      projectID: '42',
      name: 'App 2',
      enabled: true,
      meta: {},
      unify: { kind: 'custom', name: 'App 2', listed: true },
    })
  })

  it('saves the application as a custom app, leaving its URL as stored', () => {
    const a = app('7', {
      enabled: 0,
      weight: 3,
      unify: { kind: '', name: 'N', url: 'app/7' },
      sourceMeta: { size: 10 },
    })
    expect(customAppUpdatePayload(a)).toEqual({
      applicationID: '7',
      name: 'App 7',
      enabled: false,
      weight: 3,
      meta: {},
      unify: { kind: 'custom', name: 'N', url: 'app/7' },
    })
  })
})
