import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import yaml from 'js-yaml'
import { createRouter, createMemoryHistory } from 'vue-router'
import { CONCERN_HUES, RESOURCE_KINDS } from '@planetcrust/human-vue'
import admin from '../index'
import { adminNav, currentEntry, reachableGroups, reachablePermissionParts } from './adminNav'

const locale = yaml.load(
  readFileSync(
    join(
      dirname(fileURLToPath(import.meta.url)),
      '../../../../../../../locale/en/human-webapp/navigation.yaml',
    ),
    'utf8',
  ),
)

const router = createRouter({
  history: createMemoryHistory(),
  routes: admin.routes.map(r => (r.component ? { ...r, component: { render: () => null } } : r)),
})

const entries = adminNav.flatMap(g => g.items)
const all = () => true
const keys = groups => groups.flatMap(g => g.items.map(e => e.key))

describe('admin drawer', () => {
  it('leads every entry to an admin route', () => {
    const missing = entries.filter(e => !router.hasRoute(e.to.name)).map(e => e.key)
    expect(missing).toEqual([])
  })

  it('draws each heading in a hue of the colour key, and opens with one that has none', () => {
    expect(adminNav[0].concern).toBeUndefined()
    for (const g of adminNav.slice(1)) expect(Object.keys(CONCERN_HUES)).toContain(g.concern)
  })

  it('labels every heading and entry', () => {
    for (const g of adminNav.slice(1)) expect(locale.admin.groups[g.key]).toBeTruthy()
    for (const e of entries) expect(locale.admin.items[e.key]).toBeTruthy()
  })

  it('lets the spotlight find Appearance by each of its sections', () => {
    const words = locale.search.places.words.appearance.split(',').map(w => w.trim())
    for (const w of ['theme', 'sign-in screen', 'top bar', 'records pages', 'map search']) {
      expect(words).toContain(w)
    }
  })

  it('keeps Email, Files and Projects under Data, each in the data hue', () => {
    const data = adminNav.find(g => g.key === 'data').items
    expect(data.map(e => e.key)).toEqual([
      'dataSources',
      'connections',
      'email',
      'federationNodes',
      'files',
      'projects',
      'labels',
      'integrationGateway',
    ])
    for (const e of data) expect(RESOURCE_KINDS[e.kind].hue, e.key).toBe(CONCERN_HUES.data)
    expect(keys(adminNav.filter(g => g.key !== 'data'))).not.toContain('email')
  })

  it('takes every icon from a known resource kind', () => {
    for (const e of entries) expect(Object.keys(RESOURCE_KINDS)).toContain(e.kind)
  })

  it('draws Security in the shield, apart from the sign-in kind', () => {
    const security = entries.find(e => e.key === 'signIn')
    expect(RESOURCE_KINDS[security.kind].icon).toBe('pi pi-shield')
    expect(RESOURCE_KINDS['system:auth'].icon).toBe('pi pi-sign-in')
  })

  it('shows every entry to someone who may do everything, federation on', () => {
    expect(keys(reachableGroups(adminNav, { can: all, federation: true }))).toHaveLength(
      entries.length,
    )
  })

  it('drops what federation needs while it is off', () => {
    const shown = keys(reachableGroups(adminNav, { can: all, federation: false }))
    expect(shown).not.toContain('federationNodes')
    expect(reachablePermissionParts({ can: all, federation: false }).map(p => p.key)).toEqual([
      'system',
      'compose',
      'automation',
    ])
  })

  it('drops entries the viewer cannot reach, and a heading left empty', () => {
    const groups = reachableGroups(adminNav, { can: () => false, federation: true })
    expect(keys(groups)).toEqual(['dashboard'])
    expect(groups.map(g => g.key)).toEqual(['overview'])
  })

  it('opens Permissions on the first part the viewer may grant', () => {
    const can = (component, operation) => component === 'automation/' && operation === 'grant'
    const perms = reachableGroups(adminNav, { can, federation: true })
      .flatMap(g => g.items)
      .find(e => e.key === 'permissions')
    expect(perms.to).toEqual({ name: 'admin.permissions', params: { component: 'automation' } })
  })

  it('keeps an entry current on the routes named under it, and only those', () => {
    const groups = reachableGroups(adminNav, { can: all, federation: true })
    expect(currentEntry(groups, 'system.users.edit').key).toBe('users')
    expect(currentEntry(groups, 'system.userGroups.edit').key).toBe('userGroups')
    expect(currentEntry(groups, 'automation.sessions.taq').key).toBe('runs')
    expect(currentEntry(groups, 'admin.permissions').key).toBe('permissions')
    expect(currentEntry(groups, 'ui.appearance').key).toBe('appearance')
    expect(currentEntry(groups, 'compose.namespaces')).toBeNull()
  })
})

describe('admin screen hues', () => {
  const hueOf = name => admin.routes.find(r => r.name === name)?.meta.hue

  it("gives each screen its drawer entry's kind's hue", () => {
    const kindHue = type => RESOURCE_KINDS[type].hue
    expect(hueOf('system.users')).toBe(kindHue('system:user'))
    expect(hueOf('system.users.edit')).toBe(kindHue('system:user'))
    expect(hueOf('admin.permissions')).toBe(kindHue('console:permissions'))
    expect(hueOf('system.dataSources.edit')).toBe(kindHue('system:dal-connection'))
    expect(hueOf('automation.workflows')).toBe(kindHue('automation:workflow'))
    expect(hueOf('system.apiGateway.profiler')).toBe(kindHue('system:apigw-route'))
    expect(hueOf('dashboard')).toBe(kindHue('console:dashboard'))
    expect(hueOf('system.settings')).toBe(kindHue('console:security'))
  })

  it('gives a hue to every screen the drawer leads to', () => {
    const missing = admin.routes.filter(r => r.component && !r.meta.hue).map(r => r.name)
    expect(missing).toEqual([])
  })
})

describe('merged admin screens', () => {
  it.each([
    ['/admin/system/permissions', 'system'],
    ['/admin/compose/permissions', 'compose'],
    ['/admin/automation/permissions', 'automation'],
    ['/admin/federation/permissions', 'federation'],
  ])('sends %s to the %s part of Permissions', async (path, component) => {
    await router.push(path)
    expect(router.currentRoute.value.name).toBe('admin.permissions')
    expect(router.currentRoute.value.params.component).toBe(component)
  })

  it.each([
    ['/admin/ui/theming', '#theme'],
    ['/admin/ui/navigation', '#top-bar'],
    ['/admin/ui/location', '#map-search'],
  ])('sends %s to its section of Appearance', async (path, hash) => {
    await router.push(path)
    expect(router.currentRoute.value.name).toBe('ui.appearance')
    expect(router.currentRoute.value.hash).toBe(hash)
  })
})
