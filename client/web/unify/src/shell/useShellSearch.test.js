import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, inject, nextTick } from 'vue'

import {
  SEARCH_GROUPS,
  SEARCH_HINTS,
  SEARCH_KEYS,
  SEARCH_KINDS,
  accountPages,
  searchLabelsOf,
  useShellSearch,
} from './useShellSearch'

const spotlight = vi.hoisted(() => vi.fn(() => [{ label: 'Home' }]))
vi.mock('@/utils/spotlightPlaces', () => ({ spotlightPlaces: spotlight }))
vi.mock('@/sections/home/builtinApps', () => ({ builtinKey: app => app.key }))
vi.mock('@/sections/admin/sidebar/adminNav', () => ({
  adminNav: ['nav'],
  reachableGroups: vi.fn((nav, { can, federation }) => [
    { nav, canRead: can('system', 'read'), federation },
  ]),
}))

const t = (key, params) => (params ? `${key}:${JSON.stringify(params)}` : key)

// The composable inside a shell, with a screen below it that injects `$search`.
function shell({ showSearch = true, apps = [], reachable = () => true, federation = false } = {}) {
  const held = {}
  const settings = {
    get: (key, fallback) =>
      ({ 'ui.topbar.showSearch': showSearch, 'federation.enabled': federation })[key] ?? fallback,
  }
  const Screen = defineComponent({
    setup() {
      held.injected = inject('$search')
      return () => null
    },
  })
  const Shell = defineComponent({
    setup() {
      held.search = useShellSearch({
        settings,
        applicationsStore: { unifyOnly: apps },
        rbacStore: { can: vi.fn(() => true) },
        appReachable: reachable,
        router: { resolve: to => ({ href: to }) },
        t,
      })
      return () => h(Screen)
    },
  })
  mount(Shell)
  return held
}

describe('useShellSearch', () => {
  it('is available only when the instance turns the search on', () => {
    expect(shell({ showSearch: true }).search.available.value).toBe(true)
    expect(shell({ showSearch: false }).search.available.value).toBe(false)
    expect(shell({ showSearch: null }).search.available.value).toBe(false)
  })

  it('offers no places while the search is off', () => {
    const { search } = shell({ showSearch: false })
    search.setPlaces('project', [{ label: 'Setup' }])
    expect(search.places.value).toEqual([])
  })

  it('offers the spotlight places, with the admin screens left out for who cannot reach admin', () => {
    spotlight.mockClear()
    const { search } = shell({ apps: [{ key: 'admin' }], reachable: () => false })
    expect(search.places.value).toEqual([{ label: 'Home' }])
    expect(spotlight.mock.calls[0][0].adminGroups).toEqual([])
  })

  it('hands the admin screens the person may open to the spotlight places', () => {
    spotlight.mockClear()
    const { search } = shell({ apps: [{ key: 'admin' }], federation: true })
    search.places.value
    expect(spotlight.mock.calls[0][0].adminGroups).toEqual([
      { nav: ['nav'], canRead: true, federation: true },
    ])
  })

  it('puts the places a screen adds ahead of the rest, and drops them when it clears them', async () => {
    const { search, injected } = shell()
    injected.setPlaces('project', [{ label: 'Setup' }, { label: 'Design' }])
    injected.setPlaces('other', [{ label: 'Extra' }])
    await nextTick()
    expect(search.places.value.map(p => p.label)).toEqual(['Setup', 'Design', 'Extra', 'Home'])
    injected.setPlaces('project', [])
    expect(search.places.value.map(p => p.label)).toEqual(['Extra', 'Home'])
  })

  it('gives screens the search to open, and whether it is there', () => {
    const { search, injected } = shell()
    const open = vi.fn()
    search.searchRef.value = { open }
    injected.open()
    expect(open).toHaveBeenCalledTimes(1)
    expect(injected.available.value).toBe(true)
  })

  it('opens nothing while the search is not on screen', () => {
    expect(() => shell().injected.open()).not.toThrow()
  })
})

describe('searchLabelsOf', () => {
  const labels = searchLabelsOf(t)

  it('names every group, kind, hint and key', () => {
    expect(Object.keys(labels.groups)).toEqual(SEARCH_GROUPS)
    expect(Object.keys(labels.kinds)).toEqual(SEARCH_KINDS)
    expect(Object.keys(labels.hints)).toEqual(SEARCH_HINTS)
    expect(Object.keys(labels.keys)).toEqual(SEARCH_KEYS)
    expect(labels.groups.places).toBe('navigation.search.groups.places')
    expect(labels.kinds.aiSystem).toBe('navigation.search.kinds.aiSystem')
  })

  it('fills the texts that carry a value', () => {
    expect(labels.noResults('acme')).toBe('navigation.search.noResults:{"query":"acme"}')
    expect(labels.noResultsIn('People', 'acme')).toBe(
      'navigation.search.noResultsIn:{"group":"People","query":"acme"}',
    )
    expect(labels.resultCount(3)).toBe('navigation.search.resultCount:{"count":3}')
  })
})

describe('accountPages', () => {
  it('offers the profile and change password pages under the auth address', () => {
    expect(accountPages('https://auth.example/auth/')).toEqual([
      { key: 'profile', href: 'https://auth.example/auth' },
      { key: 'changePassword', href: 'https://auth.example/auth/change-password' },
    ])
  })

  it('leaves out what the topbar hides, and everything without an auth address', () => {
    expect(accountPages('/auth', { hideChangePasswordLink: true })).toEqual([
      { key: 'profile', href: '/auth' },
    ])
    expect(accountPages('/auth', { hideProfileLink: true, hideChangePasswordLink: true })).toEqual(
      [],
    )
    expect(accountPages('')).toEqual([])
  })
})
