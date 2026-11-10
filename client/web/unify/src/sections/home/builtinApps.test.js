import { describe, expect, it } from 'vitest'
import { appDescription, appGroup, builtinKey } from './builtinApps'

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
    expect(appGroup(app('compliance/'))).toBe('run')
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
