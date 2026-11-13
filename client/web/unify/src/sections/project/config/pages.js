import { NoID } from '@planetcrust/human-js'
import { pageBlock, resourceKind, withPagePreset } from '@planetcrust/human-vue'

// Build › Pages: the pages of a project revision's namespace as a tree, what
// each page is for, and where its primary layout places its blocks.

export const isID = id => !!id && String(id) !== NoID

// The page blocks @Human renders, in palette order, each with its kind's icon
// and hue and its default size on the 48-column grid.
export const BLOCKS = [
  { kind: 'AgentChat', ...pageBlock('AgentChat'), w: 24, h: 30 },
  { kind: 'Automation', ...pageBlock('Automation'), w: 24, h: 20 },
  { kind: 'Calendar', ...pageBlock('Calendar'), w: 24, h: 30 },
  { kind: 'Chart', ...pageBlock('Chart'), w: 24, h: 30 },
  { kind: 'ChatbotInbox', ...pageBlock('ChatbotInbox'), w: 48, h: 30 },
  { kind: 'Comment', ...pageBlock('Comment'), w: 24, h: 30 },
  { kind: 'Content', ...pageBlock('Content'), w: 24, h: 20 },
  { kind: 'File', ...pageBlock('File'), w: 24, h: 20 },
  { kind: 'Geometry', ...pageBlock('Geometry'), w: 24, h: 30 },
  { kind: 'IFrame', ...pageBlock('IFrame'), w: 24, h: 30 },
  { kind: 'Metric', ...pageBlock('Metric'), w: 12, h: 20 },
  { kind: 'Navigation', ...pageBlock('Navigation'), w: 48, h: 20 },
  { kind: 'Progress', ...pageBlock('Progress'), w: 12, h: 20 },
  { kind: 'Record', ...pageBlock('Record'), w: 48, h: 30 },
  { kind: 'RecordList', ...pageBlock('RecordList'), w: 48, h: 30 },
  { kind: 'RecordOrganizer', ...pageBlock('RecordOrganizer'), w: 48, h: 30 },
  { kind: 'RecordRevisions', ...pageBlock('RecordRevisions'), w: 24, h: 30 },
  { kind: 'Tabs', ...pageBlock('Tabs'), w: 48, h: 30 },
]

const UNKNOWN_BLOCK = { icon: 'pi pi-question-circle', hue: 'gray', w: 24, h: 20 }

export const blockSpec = kind => BLOCKS.find(b => b.kind === kind) || { ...UNKNOWN_BLOCK, kind }

export const GRID_COLUMNS = 48

// Pixels the preview draws per grid row; a 30-row block reads as about 100px.
export const ROW_PX = 3.4

// The shortest the preview is drawn, so an empty page still shows the grid.
export const MIN_PREVIEW_PX = 90

const byID = (a, b) => {
  const [x, y] = [String(a.pageID || ''), String(b.pageID || '')]
  return x.length - y.length || (x < y ? -1 : x > y ? 1 : 0)
}

// Pages in menu order: by weight, then by creation.
export const sortPages = pages =>
  [...(pages || [])].sort((a, b) => (Number(a.weight) || 0) - (Number(b.weight) || 0) || byID(a, b))

// The pages as nested nodes { page, children }. A page whose parent is not
// among them is a root; every list is in menu order.
export const buildTree = pages => {
  const sorted = sortPages(pages)
  const ids = new Set(sorted.map(p => String(p.pageID)))
  const nodes = new Map(sorted.map(p => [String(p.pageID), { page: p, children: [] }]))
  const roots = []
  for (const p of sorted) {
    const parent = String(p.selfID || '')
    const node = nodes.get(String(p.pageID))
    if (isID(parent) && ids.has(parent) && parent !== String(p.pageID)) {
      nodes.get(parent).children.push(node)
    } else {
      roots.push(node)
    }
  }
  // Pages caught in a parent cycle reach no root; they show as roots.
  const reached = new Set()
  const walk = list =>
    list.forEach(n => {
      reached.add(String(n.page.pageID))
      walk(n.children)
    })
  walk(roots)
  for (const p of sorted) {
    const id = String(p.pageID)
    if (reached.has(id)) continue
    const node = nodes.get(id)
    const parent = nodes.get(String(p.selfID))
    parent.children = parent.children.filter(c => c !== node)
    roots.push(node)
    walk([node])
  }
  return roots
}

// The tree depth first, each entry { page, depth, parent }.
export const flattenTree = (tree, depth = 0, parent = null) =>
  tree.flatMap(n => [
    { page: n.page, depth, parent },
    ...flattenTree(n.children, depth + 1, n.page),
  ])

export const isRecordPage = page => isID(page?.moduleID)

// The tree as Compose's page tree draws it: { key, label, data, children },
// `data` being the page with `isRecordPage` set.
export const composeTreeNodes = tree =>
  tree.map(({ page, children }) => ({
    key: String(page.pageID),
    label: page.title || page.handle || String(page.pageID),
    data: { ...page, isRecordPage: isRecordPage(page) },
    children: composeTreeNodes(children),
  }))

// Whether a page can be viewed on its own: a record page needs a record.
export const canViewPage = page => !!page && !isRecordPage(page)

// The module a page leads with a list of: its first block's, when that is a
// RecordList naming one. A dashboard that lists records under its numbers
// leads with something else.
export const leadingListModuleID = page => {
  const first = (page?.blocks || [])[0]
  return first?.kind === 'RecordList' && isID(first.options?.moduleID)
    ? String(first.options.moduleID)
    : ''
}

// `record` (opens one record), `list` (leads with a RecordList) or
// `standalone`.
export const pageKind = page =>
  isRecordPage(page) ? 'record' : leadingListModuleID(page) ? 'list' : 'standalone'

// The module a page is about: a record page's own, else the one it lists.
export const pageModuleID = page =>
  isRecordPage(page) ? String(page.moduleID) : leadingListModuleID(page)

// The layout a page renders by default: the one handled `primary`, else the
// lightest one.
export const primaryLayout = (layouts, pageID) => {
  const own = (layouts || []).filter(l => String(l.pageID) === String(pageID))
  return (
    own.find(l => l.handle === 'primary') ||
    [...own].sort((a, b) => (Number(a.weight) || 0) - (Number(b.weight) || 0))[0] ||
    null
  )
}

// What a block is called: its title, else the label of its first metric.
export const blockLabel = b => String(b?.title || b?.options?.metrics?.[0]?.label || '')

// The blocks a layout places, each with the page block's kind and name and
// the layout's position; layout entries naming no block of the page, and
// blocks drawn only inside a Tabs block, are left out.
export const placedBlocks = (page, layout) => {
  const blocks = new Map((page?.blocks || []).map(b => [String(b.blockID), b]))
  return (layout?.blocks || [])
    .map(lb => {
      const b = blocks.get(String(lb.blockID))
      if (!b || b.meta?.hidden) return null
      const [x, y, w, h] = (lb.xywh || []).map(n => Number(n) || 0)
      return { blockID: String(lb.blockID), kind: b.kind, title: blockLabel(b), x, y, w, h }
    })
    .filter(Boolean)
}

// How many grid rows the placed blocks reach down to.
export const rowsDeep = placed => placed.reduce((m, b) => Math.max(m, b.y + b.h), 0)

const pct = n => Number(((n / GRID_COLUMNS) * 100).toFixed(3))

// The scaled preview: its height in px and each block's box — left and width
// as a percentage of the 48 columns, top and height in px.
export const previewGeometry = (placed, unit = ROW_PX) => {
  const rows = rowsDeep(placed)
  return {
    rows,
    height: Math.max(Math.round(rows * unit), MIN_PREVIEW_PX),
    cells: placed.map(b => {
      const x = Math.min(Math.max(b.x, 0), GRID_COLUMNS)
      const w = Math.min(Math.max(b.w, 0), GRID_COLUMNS - x)
      return {
        ...b,
        left: pct(x),
        width: pct(w),
        top: Number((b.y * unit).toFixed(1)),
        height: Number((b.h * unit).toFixed(1)),
      }
    }),
  }
}

// The smallest n ≥ 1 for which `nameOf(n)` is no page's title yet.
export const nextPageNumber = (pages, nameOf) => {
  const titles = new Set((pages || []).map(p => String(p.title || '').trim()))
  let n = 1
  while (titles.has(nameOf(n))) n++
  return n
}

// What New page creates: a hidden, top-level, empty page, drawn in the
// navigation with the tile of its kind.
export const newPagePayload = ({ namespaceID, title }) => {
  const { icon, hue } = resourceKind('compose:page')
  return {
    namespaceID: String(namespaceID),
    title,
    selfID: '0',
    visible: false,
    blocks: [],
    config: withPagePreset({}, { icon, hue }),
  }
}

// The update request that stores `page` as read, with `changes` over it. An
// update replaces the whole page, blocks included, so every field is sent;
// a record page's module is not among them, as an update never changes it.
export const pagePayload = (page, changes = {}) => ({
  namespaceID: String(page.namespaceID),
  pageID: String(page.pageID),
  selfID: String(page.selfID || '0'),
  title: page.title,
  handle: page.handle || '',
  description: page.description || '',
  weight: page.weight || 0,
  labels: page.labels || {},
  visible: !!page.visible,
  blocks: page.blocks || [],
  config: page.config || {},
  meta: page.meta || {},
  updatedAt: page.updatedAt || null,
  ...changes,
})

// The update request that shows or hides `page`.
export const visibilityPayload = (page, visible) => pagePayload(page, { visible: !!visible })

// The update request that gives `page` a new title, description and, when
// given, nav icon preset (see withPagePreset) and labels.
export const detailsPayload = (page, { title, description, icon, hue, labels }) =>
  pagePayload(page, {
    title: String(title).trim(),
    description: String(description).trim(),
    ...(icon === undefined ? {} : { config: withPagePreset(page.config || {}, { icon, hue }) }),
    ...(labels === undefined ? {} : { labels: { ...labels } }),
  })

// The update request that puts `page` under `selfID` ('0': the top level).
export const parentPayload = (page, selfID) => pagePayload(page, { selfID: String(selfID) })

// The builder's entries: every page depth first, each with what it is
// (`kind`), the page it opens from, the module it is about and the blocks
// its primary layout places. `modules` maps a moduleID to its name.
export const builderEntries = (pages, layouts, modules = {}) =>
  flattenTree(buildTree(pages)).map(({ page, depth, parent }) => {
    const moduleID = pageModuleID(page)
    return {
      page,
      depth,
      kind: pageKind(page),
      parent: parent ? String(parent.title || '') : '',
      module: moduleID ? modules[moduleID] || moduleID : '',
      placed: placedBlocks(page, primaryLayout(layouts, page.pageID)),
    }
  })

// The builder entry of page `pageID`, or null when it is not among `pages`.
export const builderEntry = (pages, layouts, modules, pageID) =>
  builderEntries(pages, layouts, modules).find(e => String(e.page.pageID) === String(pageID)) ||
  null
