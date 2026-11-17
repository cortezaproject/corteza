import { isHue, pageIconImage, pagePreset, resourceKind } from '@planetcrust/human-vue'

// A namespace's navigation: its visible pages as a tree with no heading over
// it, then, for whoever may manage the namespace, the admin panel with
// Modules, Pages and Charts at the nav's foot, each in its kind's hue.

const hueOf = type => resourceKind(type).hue

// Pages nested under their parent (`selfID`), each level by weight. A page
// whose parent is not in the set is left out with it, as the tree always has.
export function pageTree(pages, row) {
  const kids = new Map()
  for (const p of pages) {
    const parent = p.selfID && p.selfID !== '0' ? p.selfID : '0'
    if (!kids.has(parent)) kids.set(parent, [])
    kids.get(parent).push(p)
  }
  const build = parent =>
    (kids.get(parent) || [])
      .sort((a, b) => (a.weight || 0) - (b.weight || 0))
      .map(p => ({ ...row(p), children: build(p.pageID) }))
  return build('0')
}

// A page's tile: its preset on the preset's hue, or its image; a page with no
// icon of its own has no tile.
export function pageTile(page, baseURL = '') {
  const preset = pagePreset(page)
  if (preset) return { icon: preset.icon, hue: preset.hue || undefined, bare: !preset.hue }
  const image = pageIconImage(page, baseURL)
  return image ? { image } : {}
}

// A module's tile: the icon and colour it picked, the icon bare without a
// colour; a module with no icon of its own has no tile.
export function moduleTile(module) {
  const { icon, color } = module?.meta || {}
  return icon ? { icon, hue: isHue(color) ? color : undefined, bare: !isHue(color) } : {}
}

const pageLabel = p => p.title || p.handle || p.pageID

export function composeNavGroups({ slug, pages, modules, canManage, icons, labels, baseURL = '' }) {
  const visible = pages.filter(p => p.visible)
  const groups = [
    {
      key: 'pages',
      hue: hueOf('compose:page'),
      items: pageTree(visible, p => ({
        key: p.pageID,
        label: pageLabel(p),
        search: p.handle || '',
        ...pageTile(p, baseURL),
        to: p.isRecordPage
          ? { name: 'page.record', params: { slug, pageID: p.pageID, recordID: '0' } }
          : { name: 'page', params: { slug, pageID: p.pageID } },
      })),
    },
  ]
  if (!canManage) return groups

  groups.push({
    key: 'admin',
    label: labels.adminPanel,
    hue: hueOf('compose:page'),
    foot: true,
    items: [
      {
        key: 'modules',
        label: labels.modules,
        icon: icons.module,
        hue: hueOf('compose:module'),
        to: { name: 'admin.modules', params: { slug } },
        children: modules.map(m => ({
          key: `module-${m.moduleID}`,
          label: m.name || m.handle || m.moduleID,
          search: m.handle || '',
          ...moduleTile(m),
          to: { name: 'admin.modules.edit', params: { slug, moduleID: m.moduleID } },
        })),
      },
      {
        key: 'admin-pages',
        label: labels.pages,
        icon: icons.page,
        hue: hueOf('compose:page'),
        to: { name: 'admin.pages', params: { slug } },
        children: pageTree(pages, p => ({
          key: `admin-page-${p.pageID}`,
          label: pageLabel(p),
          search: p.handle || '',
          ...pageTile(p, baseURL),
          to: { name: 'admin.pages.edit', params: { slug, pageID: p.pageID } },
        })),
      },
      {
        key: 'charts',
        label: labels.charts,
        icon: icons.chart,
        hue: hueOf('compose:chart'),
        to: { name: 'admin.charts', params: { slug } },
      },
    ],
  })
  return groups
}

// The row a Compose route sits under: a page, a module or a page in the admin
// panel, or the admin entry its screen belongs to.
export function composeCurrent(route) {
  const name = String(route.name || '')
  const { pageID, moduleID } = route.params || {}
  if (name === 'page' || name === 'page.record') return String(pageID || '')
  if (name.startsWith('admin.modules')) return moduleID ? `module-${moduleID}` : 'modules'
  if (name.startsWith('admin.pages')) return pageID ? `admin-page-${pageID}` : 'admin-pages'
  if (name.startsWith('admin.charts')) return 'charts'
  return ''
}
