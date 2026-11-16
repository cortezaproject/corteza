import { describe, expect, it } from 'vitest'
import { spotlightPlaces } from './spotlightPlaces'

const t = (key, params) => (params ? `${key}(${params.name})` : key)
const resolve = to => ({ fullPath: typeof to === 'string' ? to : `/admin/${to.name}` })
const app = (name, url, extra = {}) => ({
  name,
  enabled: true,
  unify: { name, url, listed: true },
  ...extra,
})

describe('spotlightPlaces', () => {
  it('offers Home, then reachable listed applications, then admin screens', () => {
    const places = spotlightPlaces({
      apps: [app('Compose', 'compose/'), app('Desk', '/desk')],
      appReachable: () => true,
      adminGroups: [
        { items: [{ key: 'users', kind: 'system:user', to: { name: 'system.users' } }] },
      ],
      t,
      resolve,
    })

    expect(places.map(p => [p.name, p.link])).toEqual([
      ['navigation.home', '/'],
      ['Compose', '/compose'],
      ['Desk', '/desk'],
      ['navigation.search.places.admin(navigation.admin.items.users)', '/admin/system.users'],
    ])
    expect(places[3].icon).toBe('pi pi-user')
  })

  it('leaves out an application that is off, unlisted, elsewhere or out of reach', () => {
    const places = spotlightPlaces({
      apps: [
        app('Off', 'off', { enabled: false }),
        { name: 'Unlisted', enabled: true, unify: { url: 'unlisted', listed: false } },
        app('Elsewhere', 'https://example.org/'),
        app('Denied', 'denied'),
        app('Open', 'open'),
      ],
      appReachable: a => a.name !== 'Denied',
      adminGroups: [],
      t,
      resolve,
    })

    expect(places.map(p => p.name)).toEqual(['navigation.home', 'Open'])
  })
})
