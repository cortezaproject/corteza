import { describe, expect, it } from 'vitest'
import { composeCurrent, composeNavGroups, moduleTile, pageTile, pageTree } from './composeNav'

const ICONS = { page: 'pi pi-file', module: 'pi pi-database', chart: 'pi pi-chart-bar' }
const LABELS = { pages: 'Pages', adminPanel: 'Admin panel', modules: 'Modules', charts: 'Charts' }

const page = (pageID, extra = {}) => ({ pageID, title: `P${pageID}`, visible: true, ...extra })
const preset = (src, hue) => ({
  config: { navItem: { icon: { type: 'library', src, style: hue ? { hue } : {} } } },
})

describe('pageTree', () => {
  it('nests pages under their parent, each level by weight, and drops orphans', () => {
    const tree = pageTree(
      [
        page('2', { weight: 2 }),
        page('1', { weight: 1 }),
        page('3', { selfID: '1', weight: 5 }),
        page('4', { selfID: '1', weight: 4 }),
        page('5', { selfID: '99' }),
      ],
      p => ({ key: p.pageID }),
    )
    expect(tree.map(n => n.key)).toEqual(['1', '2'])
    expect(tree[0].children.map(n => n.key)).toEqual(['4', '3'])
  })
})

describe('pageTile', () => {
  it('draws a preset on its hue, bare without one, or an image, and nothing for a page without its own icon', () => {
    expect(pageTile(page('1', preset('pi pi-users', 'teal')))).toEqual({
      icon: 'pi pi-users',
      hue: 'teal',
      bare: false,
    })
    expect(pageTile(page('1', preset('pi pi-users')))).toEqual({
      icon: 'pi pi-users',
      hue: undefined,
      bare: true,
    })
    expect(pageTile(page('1'))).toEqual({})
    const link = { config: { navItem: { icon: { type: 'link', src: 'https://x.test/a.png' } } } }
    expect(pageTile(page('1', link))).toEqual({ image: 'https://x.test/a.png' })
  })
})

describe('moduleTile', () => {
  it("draws a module's own icon and colour, the icon bare without a colour, and nothing without an icon", () => {
    expect(moduleTile({ meta: { icon: 'pi pi-box', color: 'teal' } })).toEqual({
      icon: 'pi pi-box',
      hue: 'teal',
      bare: false,
    })
    expect(moduleTile({ meta: { icon: 'pi pi-box', color: 'nope' } })).toEqual({
      icon: 'pi pi-box',
      hue: undefined,
      bare: true,
    })
    expect(moduleTile({ meta: { color: 'teal' } })).toEqual({})
    expect(moduleTile({})).toEqual({})
  })
})

describe('composeNavGroups', () => {
  const pages = [page('1'), page('2', { visible: false }), page('3', { isRecordPage: true })]
  const modules = [
    { moduleID: '7', name: 'Accounts', handle: 'account' },
    {
      moduleID: '8',
      name: 'Deals',
      handle: 'deal',
      meta: { icon: 'pi pi-briefcase', color: 'rose' },
    },
  ]
  const groups = canManage =>
    composeNavGroups({ slug: 'crm', pages, modules, canManage, icons: ICONS, labels: LABELS })

  it('lists the visible pages in blue under no heading; a record page opens a new record', () => {
    const [pagesGroup] = groups(false)
    expect(pagesGroup).toMatchObject({ key: 'pages', hue: 'blue' })
    expect(pagesGroup.label).toBeUndefined()
    expect(pagesGroup.count).toBeUndefined()
    expect(pagesGroup.items[0].icon).toBeUndefined()
    expect(pagesGroup.items.map(i => i.key)).toEqual(['1', '3'])
    expect(pagesGroup.items[1].to).toEqual({
      name: 'page.record',
      params: { slug: 'crm', pageID: '3', recordID: '0' },
    })
  })

  it('adds the admin panel only for whoever may manage the namespace', () => {
    expect(groups(false)).toHaveLength(1)
    const admin = groups(true)[1]
    expect(admin.label).toBe('Admin panel')
    expect(admin.items.map(i => [i.key, i.hue])).toEqual([
      ['modules', 'indigo'],
      ['admin-pages', undefined],
      ['charts', undefined],
    ])
    expect(admin.items[0].children[0]).toMatchObject({ key: 'module-7', search: 'account' })
    expect(admin.items[0].children[0].icon).toBeUndefined()
    expect(admin.items[0].children[1]).toMatchObject({
      key: 'module-8',
      icon: 'pi pi-briefcase',
      hue: 'rose',
    })
    // Every page is in the admin panel, hidden ones included.
    expect(admin.items[1].children.map(c => c.key)).toEqual([
      'admin-page-1',
      'admin-page-2',
      'admin-page-3',
    ])
  })
})

describe('composeCurrent', () => {
  it('marks the row a route sits under', () => {
    const at = (name, params = {}) => composeCurrent({ name, params })
    expect(at('page', { pageID: '1' })).toBe('1')
    expect(at('page.record', { pageID: '3', recordID: '9' })).toBe('3')
    expect(at('admin.modules')).toBe('modules')
    expect(at('admin.modules.edit', { moduleID: '7' })).toBe('module-7')
    expect(at('admin.modules.record.list', { moduleID: '7' })).toBe('module-7')
    expect(at('admin.pages')).toBe('admin-pages')
    expect(at('admin.pages.builder', { pageID: '1' })).toBe('admin-page-1')
    expect(at('admin.charts.edit', { chartID: '5' })).toBe('charts')
    expect(at('pages')).toBe('')
  })
})
