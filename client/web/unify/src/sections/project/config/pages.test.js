import { describe, expect, it } from 'vitest'
import {
  BLOCKS,
  buildTree,
  builderEntries,
  builderEntry,
  canViewPage,
  composeTreeNodes,
  detailsPayload,
  flattenTree,
  nextPageNumber,
  newPagePayload,
  pageKind,
  pageModuleID,
  placedBlocks,
  previewGeometry,
  primaryLayout,
  rowsDeep,
  parentPayload,
  sortPages,
  visibilityPayload,
} from './pages'

const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: '900',
  title,
  selfID: '0',
  moduleID: '0',
  weight: 0,
  visible: true,
  blocks: [],
  ...extra,
})

const listOf = moduleID => ({ blockID: '1', kind: 'RecordList', options: { moduleID } })

describe('the page tree', () => {
  it('sorts by weight, then by creation', () => {
    const pages = [
      page('30', 'C', { weight: 2 }),
      page('200', 'B', { weight: 1 }),
      page('100', 'A', { weight: 1 }),
    ]
    expect(sortPages(pages).map(p => p.title)).toEqual(['A', 'B', 'C'])
  })

  it('nests pages under their parent and keeps orphans at the top', () => {
    const tree = buildTree([
      page('3', 'Students Details', { selfID: '1', weight: 1, moduleID: '50' }),
      page('1', 'Students', { weight: 2 }),
      page('2', 'Dashboard', { weight: 1 }),
      page('4', 'Orphan', { selfID: '99', weight: 3 }),
    ])
    expect(tree.map(n => n.page.title)).toEqual(['Dashboard', 'Students', 'Orphan'])
    expect(tree[1].children.map(n => n.page.title)).toEqual(['Students Details'])
  })

  it('shows pages caught in a parent cycle at the top rather than losing them', () => {
    const tree = buildTree([page('1', 'A', { selfID: '2' }), page('2', 'B', { selfID: '1' })])
    const all = flattenTree(tree).map(e => e.page.title)
    expect(all.sort()).toEqual(['A', 'B'])
  })

  it('flattens depth first, with each page’s depth and parent', () => {
    const flat = flattenTree(
      buildTree([
        page('1', 'Students'),
        page('2', 'Students Details', { selfID: '1', moduleID: '50' }),
      ]),
    )
    expect(flat.map(e => [e.page.title, e.depth, e.parent?.title || ''])).toEqual([
      ['Students', 0, ''],
      ['Students Details', 1, 'Students'],
    ])
  })
})

describe('the tree as Compose draws it', () => {
  it('keys each node by page ID, labels it by title and marks record pages', () => {
    const nodes = composeTreeNodes(
      buildTree([
        page('1', 'Students'),
        page('2', '', { selfID: '1', moduleID: '50', handle: 'student_record' }),
      ]),
    )
    expect(nodes.map(n => [n.key, n.label, n.data.isRecordPage])).toEqual([
      ['1', 'Students', false],
    ])
    expect(nodes[0].children.map(n => [n.key, n.label, n.data.isRecordPage])).toEqual([
      ['2', 'student_record', true],
    ])
    expect(nodes[0].children[0].children).toEqual([])
  })

  it('views a page on its own unless it is a record page', () => {
    expect(canViewPage(page('1', 'Students'))).toBe(true)
    expect(canViewPage(page('2', 'Details', { moduleID: '50' }))).toBe(false)
    expect(canViewPage(null)).toBe(false)
  })
})

describe('what a page is', () => {
  it('is a record page when it names a module, a list page when it lists one', () => {
    expect(pageKind(page('1', 'R', { moduleID: '50' }))).toBe('record')
    expect(pageKind(page('2', 'L', { blocks: [listOf('51')] }))).toBe('list')
    expect(
      pageKind(page('3', 'S', { blocks: [{ blockID: '1', kind: 'Content', options: {} }] })),
    ).toBe('standalone')
    expect(pageKind(page('4', 'Unset list', { blocks: [listOf('0')] }))).toBe('standalone')
  })

  it('reads a dashboard that lists records under its numbers as a screen of its own', () => {
    const dashboard = page('5', 'D', {
      blocks: [
        { blockID: '1', kind: 'Metric', options: {} },
        { ...listOf('51'), blockID: '2' },
      ],
    })
    expect(pageKind(dashboard)).toBe('standalone')
    expect(pageModuleID(dashboard)).toBe('')
  })

  it('is about the record page’s module, else its first list’s', () => {
    expect(pageModuleID(page('1', 'R', { moduleID: '50', blocks: [listOf('51')] }))).toBe('50')
    expect(pageModuleID(page('2', 'L', { blocks: [listOf('51'), listOf('52')] }))).toBe('51')
    expect(pageModuleID(page('3', 'S'))).toBe('')
  })
})

describe('the preview', () => {
  const layouts = [
    { pageID: '1', handle: 'other', weight: 0, blocks: [] },
    {
      pageID: '1',
      handle: 'primary',
      weight: 5,
      blocks: [
        { blockID: '1', xywh: [0, 0, 48, 20] },
        { blockID: '2', xywh: [0, 20, 24, 30] },
        { blockID: '9', xywh: [24, 20, 24, 30] },
      ],
    },
    { pageID: '2', handle: 'b', weight: 2, blocks: [] },
    { pageID: '2', handle: 'a', weight: 1, blocks: [] },
  ]
  const dashboard = page('1', 'Dashboard', {
    blocks: [
      { blockID: '1', kind: 'Metric', title: 'Summary' },
      { blockID: '2', kind: 'Chart', title: 'By status' },
    ],
  })

  it('reads the layout handled primary, else the lightest', () => {
    expect(primaryLayout(layouts, '1').handle).toBe('primary')
    expect(primaryLayout(layouts, '2').handle).toBe('a')
    expect(primaryLayout(layouts, '3')).toBe(null)
  })

  it('places the page’s blocks where the layout puts them, leaving out unknown ones', () => {
    const placed = placedBlocks(dashboard, primaryLayout(layouts, '1'))
    expect(placed).toEqual([
      { blockID: '1', kind: 'Metric', title: 'Summary', x: 0, y: 0, w: 48, h: 20 },
      { blockID: '2', kind: 'Chart', title: 'By status', x: 0, y: 20, w: 24, h: 30 },
    ])
    expect(rowsDeep(placed)).toBe(50)
  })

  it('leaves out the blocks drawn inside a Tabs block, and names a metric by its label', () => {
    const tabbed = page('1', 'Dashboard', {
      blocks: [
        { blockID: '1', kind: 'Metric', title: '', options: { metrics: [{ label: 'Open' }] } },
        { blockID: '2', kind: 'Chart', title: 'By status', meta: { hidden: true } },
      ],
    })
    expect(placedBlocks(tabbed, primaryLayout(layouts, '1'))).toEqual([
      { blockID: '1', kind: 'Metric', title: 'Open', x: 0, y: 0, w: 48, h: 20 },
    ])
  })

  it('scales columns to percentages and rows to pixels', () => {
    const g = previewGeometry(placedBlocks(dashboard, primaryLayout(layouts, '1')), 2)
    expect(g.rows).toBe(50)
    expect(g.height).toBe(100)
    expect(g.cells.map(c => [c.left, c.width, c.top, c.height])).toEqual([
      [0, 100, 0, 40],
      [0, 50, 40, 60],
    ])
  })

  it('keeps an empty page at the minimum height and clamps a block to the grid', () => {
    expect(previewGeometry([]).height).toBe(90)
    const [c] = previewGeometry([
      { blockID: '1', kind: 'Content', x: 40, y: 0, w: 24, h: 10 },
    ]).cells
    expect(c.left + c.width).toBe(100)
  })

  it('lists every page with its kind, parent, module and placed blocks', () => {
    const entries = builderEntries(
      [
        dashboard,
        page('3', 'Students', { weight: 2, blocks: [listOf('50')] }),
        page('4', 'Students Details', { selfID: '3', moduleID: '50' }),
      ],
      layouts,
      { 50: 'Student' },
    )
    expect(entries.map(e => [e.page.title, e.kind, e.parent, e.module, e.placed.length])).toEqual([
      ['Dashboard', 'standalone', '', '', 2],
      ['Students', 'list', '', 'Student', 0],
      ['Students Details', 'record', 'Students', 'Student', 0],
    ])
  })
})

describe('one page in the builder', () => {
  it('finds the entry of the page asked for, with its parent', () => {
    const pages = [
      page('3', 'Students'),
      page('4', 'Students Details', { selfID: '3', moduleID: '50' }),
    ]
    const e = builderEntry(pages, [], { 50: 'Student' }, 4)
    expect([e.page.title, e.kind, e.parent, e.module]).toEqual([
      'Students Details',
      'record',
      'Students',
      'Student',
    ])
    expect(builderEntry(pages, [], {}, '99')).toBeNull()
  })
})

describe('the block palette', () => {
  it('holds the blocks @Human renders, SocialFeed left out', () => {
    expect(BLOCKS.map(b => b.kind)).toEqual([
      'AgentChat',
      'Automation',
      'Calendar',
      'Chart',
      'ChatbotInbox',
      'Comment',
      'Content',
      'File',
      'Geometry',
      'IFrame',
      'Metric',
      'Navigation',
      'Progress',
      'Record',
      'RecordList',
      'RecordOrganizer',
      'RecordRevisions',
      'Tabs',
    ])
  })
})

describe('writes', () => {
  it('gives a page its details and icon preset, keeping the rest of its config', () => {
    const p = page('7', 'Old', { config: { navItem: { expanded: true } } })
    const payload = detailsPayload(p, {
      title: ' Students ',
      description: '',
      icon: 'pi pi-table',
      hue: 'teal',
    })
    expect(payload).toMatchObject({ title: 'Students', description: '' })
    expect(payload.config).toEqual({
      navItem: {
        expanded: true,
        icon: { type: 'library', src: 'pi pi-table', style: { hue: 'teal' } },
      },
    })
  })

  it('leaves an image icon alone when no preset is picked, and clears a preset', () => {
    const image = { navItem: { icon: { type: 'link', src: 'https://x/y.png' } } }
    const withImage = page('7', 'P', { config: image })
    expect(detailsPayload(withImage, { title: 'P', description: '', icon: '' }).config).toBe(image)

    const withPreset = page('7', 'P', {
      config: { navItem: { icon: { type: 'library', src: 'pi pi-file' } } },
    })
    expect(
      detailsPayload(withPreset, { title: 'P', description: '', icon: '' }).config.navItem.icon,
    ).toEqual({})
    expect(detailsPayload(withPreset, { title: 'P', description: '' }).config).toBe(
      withPreset.config,
    )
  })

  it('sends the labels picked, and the stored ones when none are given', () => {
    const labelled = page('7', 'P', { labels: { gdpr: '' } })
    expect(
      detailsPayload(labelled, { title: 'P', description: '', labels: { tier: '' } }).labels,
    ).toEqual({ tier: '' })
    expect(detailsPayload(labelled, { title: 'P', description: '' }).labels).toEqual({ gdpr: '' })
  })

  it('names a new page after the first free number', () => {
    const nameOf = n => `Page ${n}`
    expect(nextPageNumber([page('1', 'Page 1'), page('2', 'Page 3')], nameOf)).toBe(2)
  })

  it('creates a hidden, top-level, empty page', () => {
    expect(newPagePayload({ namespaceID: 900, title: 'Page 1' })).toEqual({
      namespaceID: '900',
      title: 'Page 1',
      selfID: '0',
      visible: false,
      blocks: [],
      config: {
        navItem: { icon: { type: 'library', src: 'pi pi-th-large', style: { hue: 'blue' } } },
      },
    })
  })

  it('flips visibility and sends the page back whole, blocks and updatedAt included', () => {
    const blocks = [{ blockID: '1', kind: 'Record', xywh: [0, 0, 48, 30], options: {} }]
    const p = page('7', 'Students Details', {
      selfID: '3',
      moduleID: '50',
      visible: false,
      blocks,
      weight: 4,
      updatedAt: '2026-10-01T10:00:00Z',
    })
    const payload = visibilityPayload(p, true)
    expect(payload).toMatchObject({
      namespaceID: '900',
      pageID: '7',
      selfID: '3',
      visible: true,
      weight: 4,
      blocks,
      updatedAt: '2026-10-01T10:00:00Z',
    })
    expect(visibilityPayload({ ...p, updatedAt: undefined }, false).updatedAt).toBe(null)
  })

  it('moves a page under another, sending everything else as read', () => {
    const blocks = [{ blockID: '1', kind: 'Record', xywh: [0, 0, 48, 30], options: {} }]
    const p = page('7', 'Students Details', {
      selfID: '3',
      moduleID: '50',
      visible: false,
      blocks,
      weight: 4,
      handle: 'details',
      description: 'One student',
      labels: { x: 'y' },
      config: { buttons: {} },
      meta: { a: 1 },
      updatedAt: '2026-10-01T10:00:00Z',
    })
    expect(parentPayload(p, '0')).toEqual({
      namespaceID: '900',
      pageID: '7',
      selfID: '0',
      title: 'Students Details',
      handle: 'details',
      description: 'One student',
      weight: 4,
      labels: { x: 'y' },
      visible: false,
      blocks,
      config: { buttons: {} },
      meta: { a: 1 },
      updatedAt: '2026-10-01T10:00:00Z',
    })
    expect(parentPayload(p, 12).selfID).toBe('12')
  })
})
