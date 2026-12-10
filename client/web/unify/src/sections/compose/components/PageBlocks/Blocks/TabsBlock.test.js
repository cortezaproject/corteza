import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('../registry', () => ({
  resolveBlock: () => ({
    props: ['block'],
    template:
      '<div class="inner" :data-wrap="block.style?.wrap?.kind" :data-border="String(block.style?.border?.enabled)" />',
  }),
}))

import TabsBlock from './TabsBlock.vue'

// A tab label is an author-typed template, the same as the block title beneath
// it — `${record.values.name}` names the tab after the record that is open.

const TabsStub = { name: 'TabsStub', template: '<div><slot /></div>' }
const TabListStub = { name: 'TabListStub', template: '<div><slot /></div>' }
const TabStub = { name: 'TabStub', template: '<div class="tab"><slot /></div>' }
const PanelsStub = { name: 'PanelsStub', template: '<div />' }

const USER = { userID: '42', name: 'Ada' }
const RECORD = { recordID: '7', ownedBy: '3', values: { name: 'Acme' } }

const INNER = { blockID: 'B2', kind: 'Content', title: 'Inner' }

function mountBlock(tabs, record) {
  return mount(TabsBlock, {
    props: {
      block: { blockID: 'B1', options: { tabs } },
      blocks: [INNER],
      record,
    },
    global: {
      stubs: {
        Tabs: TabsStub,
        TabList: TabListStub,
        Tab: TabStub,
        TabPanels: PanelsStub,
        TabPanel: PanelsStub,
        Menu: true,
      },
      directives: { ripple: {} },
      provide: { $Auth: { user: USER }, $pageBuilder: null },
      mocks: { $t: k => k },
    },
  })
}

const labels = w => w.findAll('.tab').map(t => t.text())

describe('TabsBlock tab labels', () => {
  it('interpolates the record into a tab label', () => {
    const w = mountBlock([{ blockID: 'B2', title: '${record.values.name} (${recordID})' }], RECORD)

    expect(labels(w)).toEqual(['Acme (7)'])
  })

  it('interpolates the signed-in user with no record', () => {
    const w = mountBlock([{ blockID: 'B2', title: 'Welcome, ${user.name}' }])

    expect(labels(w)).toEqual(['Welcome, Ada'])
  })

  it('shows a record template as authored off a record page', () => {
    const w = mountBlock([{ blockID: 'B2', title: '${record.values.name}' }])

    expect(labels(w)).toEqual(['${record.values.name}'])
  })

  it('leaves a plain label alone', () => {
    const w = mountBlock([{ blockID: 'B2', title: 'Details' }], RECORD)

    expect(labels(w)).toEqual(['Details'])
  })
})

// Panels drawn, so what a tab renders can be read.
const OpenPanelStub = { name: 'OpenPanelStub', template: '<div class="panel"><slot /></div>' }

function mountWith({ tabs, blocks, builder = false, preview = false }) {
  return mount(TabsBlock, {
    props: { block: { blockID: 'B1', options: { tabs } }, blocks },
    global: {
      stubs: {
        Tabs: TabsStub,
        TabList: TabListStub,
        Tab: TabStub,
        TabPanels: OpenPanelStub,
        TabPanel: OpenPanelStub,
        Menu: true,
      },
      directives: { ripple: {} },
      provide: {
        $Auth: { user: USER },
        $pageBuilder: builder ? {} : null,
        ...(preview ? { blockPreview: true } : {}),
      },
      mocks: { $t: k => k },
    },
  })
}

const CARD = {
  blockID: 'B2',
  kind: 'Content',
  title: 'Notes',
  style: { wrap: { kind: 'card' }, border: { enabled: true } },
}

describe('TabsBlock tab of a block that is not shown', () => {
  // The page hands the tabs block only the blocks the viewer may see: one hidden
  // by its visibility condition is simply not among them.
  it('drops the tab on the page, title or not', () => {
    const w = mountWith({
      tabs: [
        { blockID: 'B2', title: 'Notes' },
        { blockID: 'B9', title: 'Secret' },
      ],
      blocks: [CARD],
    })

    expect(labels(w)).toEqual(['Notes'])
    expect(w.text()).not.toContain('block.tabs.noBlock')
  })

  it('keeps it in the builder, so it can be fixed', () => {
    const w = mountWith({
      tabs: [{ blockID: 'B9', title: 'Secret' }],
      blocks: [CARD],
      builder: true,
    })

    expect(labels(w)).toEqual(['Secret'])
    expect(w.text()).toContain('block.tabs.noBlock')
  })

  it('keeps a titled tab that names no block', () => {
    const w = mountWith({ tabs: [{ title: 'Later' }], blocks: [CARD] })

    expect(labels(w)).toEqual(['Later'])
  })
})

describe('TabsBlock tabbed block chrome', () => {
  it('draws the tabbed block without its own card or border', () => {
    const w = mountWith({ tabs: [{ blockID: 'B2', title: 'Notes', lazy: false }], blocks: [CARD] })
    const inner = w.get('.inner')

    expect(inner.attributes('data-wrap')).toBe('plain')
    expect(inner.attributes('data-border')).toBe('false')
  })

  it('leaves the block on the page untouched', () => {
    mountWith({ tabs: [{ blockID: 'B2', title: 'Notes', lazy: false }], blocks: [CARD] })

    expect(CARD.style.wrap.kind).toBe('card')
    expect(CARD.style.border.enabled).toBe(true)
  })
})

describe('TabsBlock label fallback', () => {
  it("names an untitled tab after its block's title", () => {
    const w = mountWith({ tabs: [{ blockID: 'B2', title: '' }], blocks: [CARD] })

    expect(labels(w)).toEqual(['Notes'])
  })

  it("names an untitled tab of an untitled block after the block's kind", () => {
    const w = mountWith({
      tabs: [{ blockID: 'B2', title: '' }],
      blocks: [{ ...CARD, title: '' }],
    })

    expect(labels(w)).toEqual(['Content'])
  })
})

const TWO_TABS = [{ blockID: 'B2', title: 'Details' }, { title: 'Later' }]

function mountStyled(style) {
  return mount(TabsBlock, {
    props: {
      block: { blockID: 'B1', options: style ? { tabs: TWO_TABS, style } : { tabs: TWO_TABS } },
      blocks: [INNER],
    },
    global: {
      stubs: {
        Tabs: { name: 'TabsStub', template: '<div class="tabs"><slot /></div>' },
        TabList: { name: 'TabListStub', template: '<div class="list"><slot /></div>' },
        Tab: TabStub,
        TabPanels: PanelsStub,
        TabPanel: PanelsStub,
        Menu: true,
      },
      directives: { ripple: {} },
      provide: { $Auth: { user: USER }, $pageBuilder: null },
      mocks: { $t: k => k },
    },
  })
}

const tabClasses = w => w.findAll('.tab').map(t => t.classes())

describe('TabsBlock look', () => {
  it('starts at the left with tabs as wide as their labels when no style is stored', () => {
    const w = mountStyled()

    expect(w.get('.list').classes()).toContain('tabs-block__list--left')
    expect(w.get('.list').classes()).not.toContain('tabs-block__list--justify')
    for (const classes of tabClasses(w)) expect(classes).not.toContain('flex-1')
  })

  it('fills the keys a partly stored style leaves out the same way', () => {
    const w = mountStyled({ appearance: 'small' })

    expect(w.get('.list').classes()).toContain('tabs-block__list--left')
    for (const classes of tabClasses(w)) expect(classes).not.toContain('flex-1')
  })

  it('keeps a stored Justify', () => {
    const w = mountStyled({ justify: 'justify', alignment: 'center' })

    expect(w.get('.list').classes()).toContain('tabs-block__list--justify')
    for (const classes of tabClasses(w)) expect(classes).toContain('flex-1')
  })

  it('keeps a stored alignment', () => {
    const w = mountStyled({ justify: 'none', alignment: 'right' })

    expect(w.get('.list').classes()).toContain('tabs-block__list--right')
  })

  it('names the appearance and the orientation on the block for its styling', () => {
    expect(mountStyled({ appearance: 'pills' }).get('.tabs').classes()).toContain(
      'tabs-block--pills',
    )
    expect(mountStyled({ appearance: 'small' }).get('.tabs').classes()).toContain(
      'tabs-block--small',
    )
    expect(mountStyled({ orientation: 'vertical' }).get('.tabs').classes()).toContain(
      'tabs-block--vertical',
    )
    expect(mountStyled().get('.tabs').classes()).not.toContain('tabs-block--pills')
  })

  it('draws no rule under a tab of its own, whatever the style', () => {
    for (const style of [undefined, { orientation: 'vertical' }, { appearance: 'pills' }]) {
      for (const classes of tabClasses(mountStyled(style))) {
        expect(classes).toContain('border-0')
        expect(classes).not.toContain('border-b')
      }
    }
  })
})

describe('TabsBlock in the builder preview', () => {
  // The preview sits inside the builder, which offers tab editing on its canvas.
  const tabMenus = w => w.findAll('.pi-ellipsis-v').length

  it('offers tab editing on the canvas', () => {
    const w = mountWith({
      tabs: [{ blockID: 'B2', title: 'Notes' }],
      blocks: [CARD],
      builder: true,
    })
    expect(tabMenus(w)).toBe(1)
  })

  it('offers none in the preview, and drops a tab the page would drop', () => {
    const w = mountWith({
      tabs: [
        { blockID: 'B2', title: 'Notes' },
        { blockID: 'B9', title: 'Secret' },
      ],
      blocks: [CARD],
      builder: true,
      preview: true,
    })
    expect(tabMenus(w)).toBe(0)
    expect(labels(w)).toEqual(['Notes'])
  })
})
