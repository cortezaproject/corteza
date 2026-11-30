import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import yaml from 'js-yaml'
import { adminNav } from '@/sections/admin/sidebar/adminNav'
import { spotlightPlaces } from './spotlightPlaces'

const english = file =>
  yaml.load(
    readFileSync(
      join(dirname(fileURLToPath(import.meta.url)), '../../../../../locale/en/human-webapp', file),
      'utf8',
    ),
  )
const places = english('navigation.yaml').search.places
const home = english('home.yaml')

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

  // t as vue-i18n answers it: the key itself for a message that does not exist
  const messages = {
    'navigation.search.places.about.users': 'Invite and edit people',
    'navigation.search.places.words.users': 'people, invite , ',
    'navigation.search.places.words.apps.desk': 'tickets',
    'navigation.search.places.about.changePassword': 'A new password',
    'home.apps.builtin.desk': 'Requests and incidents',
  }
  const real = (key, params) => messages[key] || (params ? `${key}(${params.name})` : key)

  it('gives a place the words it answers to and what it is for', () => {
    const [, desk, users, roles] = spotlightPlaces({
      apps: [app('Desk', 'desk')],
      appReachable: () => true,
      adminGroups: [
        {
          items: [
            { key: 'users', kind: 'system:user', to: { name: 'system.users' } },
            { key: 'roles', kind: 'system:role', to: { name: 'system.roles' } },
          ],
        },
      ],
      t: real,
      resolve,
    })

    expect(desk).toMatchObject({ about: 'Requests and incidents', keywords: ['tickets'] })
    expect(users).toMatchObject({ about: 'Invite and edit people', keywords: ['people', 'invite'] })
    expect(roles).toMatchObject({ about: '', keywords: [] })
  })

  it('offers the account pages it is given, opened by their address', () => {
    const list = spotlightPlaces({
      apps: [],
      appReachable: () => true,
      adminGroups: [],
      account: [{ key: 'changePassword', href: 'https://auth.example/change-password' }],
      t: real,
      resolve,
    })

    expect(list[1]).toMatchObject({
      name: 'navigation.search.places.account(navigation.userSettings.changePassword)',
      href: 'https://auth.example/change-password',
      about: 'A new password',
    })
  })
})

describe('the English place texts', () => {
  it('say what every admin screen is for and the words it answers to', () => {
    for (const e of adminNav.flatMap(g => g.items)) {
      expect(places.about[e.key], e.key).toBeTruthy()
      expect(places.words[e.key], e.key).toBeTruthy()
    }
  })

  it('cover both account pages and every built-in application', () => {
    for (const key of ['profile', 'changePassword']) {
      expect(places.about[key], key).toBeTruthy()
      expect(places.words[key], key).toBeTruthy()
    }
    for (const key of Object.keys(home.apps.builtin)) {
      expect(places.words.apps[key], key).toBeTruthy()
    }
  })
})
