import { describe, expect, it } from 'vitest'
import {
  appRoute,
  customAppFacts,
  customAppUpdatePayload,
  declaredModules,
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

  it('carries the labels an application wears', () => {
    expect(customAppFacts(app('3', { labels: { foo: '' } })).labels).toEqual({ foo: '' })
    expect(customAppFacts(app('4')).labels).toEqual({})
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
      meta: { icon: 'pi pi-window-maximize', color: 'blue' },
      unify: { kind: 'custom', name: 'App 2', listed: true },
    })
  })

  it('saves the application as a custom app, leaving its URL as stored', () => {
    const a = app('7', {
      enabled: 0,
      weight: 3,
      labels: { gdpr: '', 'human/origin': 'x' },
      unify: { kind: '', name: 'N', url: 'app/7' },
      sourceMeta: { size: 10 },
    })
    expect(customAppUpdatePayload(a)).toEqual({
      applicationID: '7',
      name: 'App 7',
      enabled: false,
      weight: 3,
      meta: {},
      labels: { gdpr: '', 'human/origin': 'x' },
      unify: { kind: 'custom', name: 'N', url: 'app/7' },
    })
  })
})
