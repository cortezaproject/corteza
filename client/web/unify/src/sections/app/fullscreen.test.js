import { describe, expect, it } from 'vitest'
import { appHidesTopbar } from './fullscreen'

const apps = {
  '/app/1': { sourceMeta: { fullscreen: true } },
  '/app/2': { sourceMeta: { fullscreen: false } },
  '/app/3': {},
}
const appForPath = path => apps[path]
const route = path => ({ name: 'app', path })

describe('appHidesTopbar', () => {
  it('hides it for an application whose page declares full screen', () => {
    expect(appHidesTopbar(route('/app/1'), appForPath)).toBe(true)
  })

  it('keeps it otherwise, and while the application is not known', () => {
    expect(appHidesTopbar(route('/app/2'), appForPath)).toBe(false)
    expect(appHidesTopbar(route('/app/3'), appForPath)).toBe(false)
    expect(appHidesTopbar(route('/app/4'), appForPath)).toBe(false)
  })

  it('keeps it on any route but the app view', () => {
    expect(appHidesTopbar({ name: 'home', path: '/app/1' }, appForPath)).toBe(false)
  })
})
