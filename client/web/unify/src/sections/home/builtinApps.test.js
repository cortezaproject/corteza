import { describe, expect, it } from 'vitest'
import { appDescription, builtinKey } from './builtinApps'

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

describe('appDescription', () => {
  it("prefers the application's own description", () => {
    expect(appDescription(app('desk/', {}, { description: 'Ours' }), t)).toBe('Ours')
  })

  it('falls back to the shipped line for a built-in only', () => {
    expect(appDescription(app('desk/'), t)).toBe('t:home.apps.builtin.desk')
    expect(appDescription(app('app/1'), t)).toBe('')
  })
})
