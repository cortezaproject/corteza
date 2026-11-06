import { describe, expect, it } from 'vitest'
import { appDescription, appGroup, appTile, builtinKey } from './builtinApps'

const t = key => `t:${key}`
const app = (url, unify = {}, meta = {}) => ({ unify: { url, ...unify }, meta })

describe('builtinKey', () => {
  it('reads the built-in from the URL, slashes and case aside', () => {
    expect(builtinKey(app('desk/'))).toBe('desk')
    expect(builtinKey(app('/Admin/'))).toBe('admin')
    expect(builtinKey(app('https://example.com/desk/'))).toBe('')
    expect(builtinKey(app('app/123'))).toBe('')
  })
})

describe('appGroup', () => {
  it('keeps the group the application carries', () => {
    expect(appGroup(app('desk/', { group: 'administer' }))).toBe('administer')
  })

  it('places a built-in without one where it belongs', () => {
    expect(appGroup(app('desk/'))).toBe('run')
    expect(appGroup(app('admin/'))).toBe('administer')
    expect(appGroup(app('project/'))).toBe('build')
  })

  it('puts any other application, or an unknown group, under build', () => {
    expect(appGroup(app('app/1'))).toBe('build')
    expect(appGroup(app('desk/', { group: 'elsewhere' }))).toBe('run')
  })
})

describe('appDescription', () => {
  it("prefers the application's own description", () => {
    expect(appDescription(app('desk/', {}, { description: 'Ours' }), t)).toBe('Ours')
  })

  it('falls back to the shipped line for a built-in only', () => {
    expect(appDescription(app('desk/'), t)).toBe('t:home.apps.builtin.desk')
    expect(appDescription(app('app/1'), t)).toBe('')
  })
})

describe('appTile', () => {
  const KINDS = {
    'system:application': { icon: 'pi pi-window-maximize', hue: 'teal' },
    'system:project': { icon: 'pi pi-folder', hue: 'blue' },
    'automation:ng-automation': { icon: 'pi pi-bolt', hue: 'orange' },
    'system:agent': { icon: 'pi pi-sparkles', hue: 'violet' },
  }
  const ownTile = (own, type) => ({
    icon: own?.icon || KINDS[type].icon,
    hue: own?.color || KINDS[type].hue,
  })
  const deps = { ownTile, concernHues: { automation: 'orange', ai: 'violet', data: 'indigo' } }

  it("draws an application's own icon and colour first", () => {
    expect(appTile(app('taq/', {}, { icon: 'pi pi-star', color: 'rose' }), deps)).toEqual({
      icon: 'pi pi-star',
      hue: 'rose',
    })
  })

  it("draws a built-in as its kind, in its concern's hue where it has one", () => {
    expect(appTile(app('taq/'), deps)).toEqual({ icon: 'pi pi-bolt', hue: 'orange' })
    expect(appTile(app('/project'), deps)).toEqual({ icon: 'pi pi-folder', hue: 'blue' })
  })

  it('draws any other application as an application', () => {
    expect(appTile(app('app/1'), deps)).toEqual({ icon: 'pi pi-window-maximize', hue: 'teal' })
  })
})
