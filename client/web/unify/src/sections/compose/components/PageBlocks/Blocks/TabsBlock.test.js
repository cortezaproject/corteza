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

function mountWith({ tabs, blocks, builder = false }) {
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
      provide: { $Auth: { user: USER }, $pageBuilder: builder ? {} : null },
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
