import { describe, it, expect, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'

import PageBlock from './PageBlock.vue'
import { foldedRows } from '../fold'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'

// A block's title and description are author-typed templates, the way its
// prefilter is — the card chrome, the magnify dialog header and the iframe's
// accessible name all read the same string.

// Renders the header slot whether or not the dialog is open, so the header's
// binding is assertable without driving the magnify button.
const DialogStub = {
  name: 'DialogStub',
  template: '<div class="dialog"><slot name="header" /></div>',
}

const USER = { userID: '42', name: 'Ada' }
const RECORD = { recordID: '7', ownedBy: '3', values: { name: 'Acme' } }

function mountBlock(block, record) {
  return mount(PageBlock, {
    props: { block, record },
    global: {
      components: { CDialog },
      stubs: { Dialog: DialogStub, Button: true },
      directives: { tooltip: {} },
      provide: { $Auth: { user: USER } },
      mocks: { $t: k => k },
    },
  })
}

const title = w => w.get('[data-block-part="title"]').text()
const subtitle = w => w.get('[data-block-part="description"]').text()

describe('PageBlock title and description', () => {
  it('interpolates the record into the title and the description', () => {
    const w = mountBlock(
      { title: '${record.values.name} — ${recordID}', description: 'owned by ${ownerID}' },
      RECORD,
    )

    expect(title(w)).toBe('Acme — 7')
    expect(subtitle(w)).toBe('owned by 3')
  })

  it('interpolates the signed-in user with no record', () => {
    const w = mountBlock({ title: 'Welcome, ${user.name}', description: 'user ${userID}' })

    expect(title(w)).toBe('Welcome, Ada')
    expect(subtitle(w)).toBe('user 42')
  })

  it('shows a record template as authored off a record page', () => {
    const w = mountBlock({ title: '${record.values.name}', description: '' })

    expect(title(w)).toBe('${record.values.name}')
  })

  it('shows an unparsable template as authored', () => {
    const w = mountBlock({ title: '${record.values.name', description: '' }, RECORD)

    expect(title(w)).toBe('${record.values.name')
  })

  it('interpolates the magnify dialog header from the same title', () => {
    const w = mountBlock(
      { title: '${record.values.name}', options: { magnifyOption: 'modal' } },
      RECORD,
    )

    expect(w.get('.dialog').text()).toBe('Acme')
  })

  it('leaves a plain title alone', () => {
    const w = mountBlock({ title: 'Open leads', description: 'All of them' })

    expect(title(w)).toBe('Open leads')
    expect(subtitle(w)).toBe('All of them')
  })
})

// The block root is the only hook a stylesheet written in admin > theming has:
// the author's ID and classes from the configurator, plus `page-block` and the
// kind so a rule can reach a whole class of blocks.
describe('PageBlock custom CSS hooks', () => {
  const root = w => w.get('.page-block')

  it('puts the authored ID and classes on the block root', () => {
    const w = mountBlock({
      kind: 'Chart',
      blockID: '12',
      meta: { customID: 'sales-chart', customCSSClass: 'wide highlight' },
    })

    expect(root(w).attributes('id')).toBe('sales-chart')
    expect(root(w).classes()).toEqual(
      expect.arrayContaining(['page-block', 'Chart', 'wide', 'highlight']),
    )
  })

  it('falls back to the block ID when none is authored', () => {
    const w = mountBlock({ kind: 'Content', blockID: '12' })

    expect(root(w).attributes('id')).toBe('12')
  })

  it('leaves an unsaved block without an ID', () => {
    const w = mountBlock({ kind: 'Content', blockID: '0', meta: { tempID: 'abc' } })

    expect(root(w).attributes('id')).toBeUndefined()
  })
})

// A collapsible block folds to its header from a chevron in the header. The
// viewer's choice outlives the page in this browser; the grid around it is
// told how many rows the block keeps, so it can move the blocks below.
describe('PageBlock collapsing', () => {
  const ButtonStub = {
    name: 'ButtonStub',
    props: ['icon'],
    emits: ['click'],
    template: `<button :data-icon="icon" @click="$emit('click')" />`,
  }

  function mountFolding(block, { editable = false, footer = false, pageID = '900' } = {}) {
    const calls = []
    const fold = {
      editable: { value: editable },
      pageID: { value: pageID },
      set: (b, rows) => calls.push([b.blockID, rows]),
    }
    const w = mount(PageBlock, {
      props: { block },
      slots: { default: '<p class="body">body</p>', ...(footer ? { footer: 'foot' } : {}) },
      global: {
        components: { CDialog },
        stubs: { Dialog: DialogStub, Button: ButtonStub },
        directives: { tooltip: {} },
        provide: { $Auth: { user: USER }, pageBlockFold: fold },
        mocks: { $t: k => k },
      },
    })
    return { w, calls }
  }

  const toggle = w => w.find('[data-test-id="block-collapse"]')
  const isFolded = w => w.get('[data-block-part="body"]').classes().includes('hidden')
  const hasHairline = w => w.get('[data-block-part="header"]').classes().includes('border-b')
  const key = (pageID, blockID) => `compose.page.${pageID}.block.${blockID}.collapsed`

  beforeEach(() => window.localStorage.clear())

  it('offers no toggle on a block that is not collapsible', () => {
    const { w } = mountFolding({ blockID: '1', title: 'T', meta: {} })

    expect(toggle(w).exists()).toBe(false)
    expect(isFolded(w)).toBe(false)
  })

  it('folds to the header and back, keeping the content mounted', async () => {
    const { w, calls } = mountFolding({ blockID: '1', title: 'T', meta: { collapsible: true } })

    expect(isFolded(w)).toBe(false)
    expect(toggle(w).attributes('data-icon')).toBe('pi pi-chevron-up')

    await toggle(w).trigger('click')
    await nextTick()

    expect(isFolded(w)).toBe(true)
    expect(hasHairline(w)).toBe(false)
    expect(w.find('.body').exists()).toBe(true)
    expect(toggle(w).attributes('data-icon')).toBe('pi pi-chevron-down')
    expect(calls.at(-1)).toEqual(['1', foldedRows(0)])

    await toggle(w).trigger('click')

    expect(isFolded(w)).toBe(false)
    expect(hasHairline(w)).toBe(true)
    expect(calls.at(-1)).toEqual(['1', 0])
  })

  it('drops the footer while folded', async () => {
    const { w } = mountFolding(
      { blockID: '1', title: 'T', meta: { collapsible: true, startCollapsed: true } },
      { footer: true },
    )

    expect(w.find('[data-block-part="footer"]').exists()).toBe(false)
  })

  it('starts folded when the author says so, and tells the grid', async () => {
    const { w, calls } = mountFolding({
      blockID: '1',
      title: 'T',
      meta: { collapsible: true, startCollapsed: true },
    })
    await nextTick()

    expect(isFolded(w)).toBe(true)
    expect(calls).toEqual([['1', foldedRows(0)]])
  })

  it("remembers the viewer's choice over the author's start state", async () => {
    const block = { blockID: '7', title: 'T', meta: { collapsible: true, startCollapsed: true } }
    const first = mountFolding(block).w
    await toggle(first).trigger('click')

    expect(window.localStorage.getItem(key('900', '7'))).toBe('0')
    expect(isFolded(mountFolding(block).w)).toBe(false)
  })

  // Block IDs count from 1 on every page, so block 2 here is not block 2 there.
  it("keeps one page's choice off the same block ID on another page", async () => {
    const block = { blockID: '2', title: 'T', meta: { collapsible: true } }
    const first = mountFolding(block, { pageID: '900' }).w
    await toggle(first).trigger('click')

    expect(isFolded(mountFolding(block, { pageID: '900' }).w)).toBe(true)
    expect(isFolded(mountFolding(block, { pageID: '901' }).w)).toBe(false)
  })

  it('does not remember the choice off a saved page', async () => {
    const { w } = mountFolding(
      { blockID: '2', title: 'T', meta: { collapsible: true } },
      { pageID: '0' },
    )
    await toggle(w).trigger('click')

    expect(window.localStorage.length).toBe(0)
  })

  it('does not remember the choice for an unsaved block', async () => {
    const { w } = mountFolding({ blockID: '0', title: 'T', meta: { collapsible: true } })
    await toggle(w).trigger('click')

    expect(window.localStorage.length).toBe(0)
  })

  it('never folds in the builder', () => {
    const { w, calls } = mountFolding(
      { blockID: '1', title: 'T', meta: { collapsible: true, startCollapsed: true } },
      { editable: true },
    )

    expect(toggle(w).exists()).toBe(false)
    expect(isFolded(w)).toBe(false)
    expect(calls).toEqual([])
  })
})

// The builder's select spells off as 'disabled' and stores ''; a page written
// through the API or MCP may carry either.
describe('PageBlock magnify button', () => {
  const magnifyButtons = w =>
    w.findAll('button-stub').filter(b => b.attributes('icon') === 'pi pi-search-plus')

  for (const [option, shown] of [
    ['', false],
    ['disabled', false],
    ['modal', true],
    ['fullscreen', true],
  ]) {
    it(`${shown ? 'shows' : 'hides'} the button for ${JSON.stringify(option)}`, () => {
      const w = mountBlock({ title: 'T', options: { magnifyOption: option } })

      expect(magnifyButtons(w)).toHaveLength(shown ? 1 : 0)
    })
  }
})

describe('PageBlock magnified size', () => {
  const dialogStyle = w => w.get('.dialog').element.style

  it('opens fullscreen edge to edge', () => {
    const w = mountBlock({ title: 'T', options: { magnifyOption: 'fullscreen' } })

    expect(dialogStyle(w).width).toBe('100vw')
    expect(dialogStyle(w).height).toBe('100vh')
    expect(dialogStyle(w).borderRadius).toMatch(/^0(px)?$/)
  })

  it('opens modal inside the viewport', () => {
    const w = mountBlock({ title: 'T', options: { magnifyOption: 'modal' } })

    expect(dialogStyle(w).width).toBe('90vw')
    expect(dialogStyle(w).height).toBe('90vh')
  })
})

// A long title wraps rather than ending in an ellipsis.
describe('PageBlock long title', () => {
  const LONG = 'Quarterly revenue by region and product line for the current fiscal year'

  it('wraps the card title', () => {
    const w = mountBlock({ title: LONG })
    const holder = w.get('[data-block-part="title"]')

    expect(holder.text()).toBe(LONG)
    expect(holder.classes()).toContain('whitespace-normal')
    expect(holder.classes()).not.toContain('truncate')
  })

  it('wraps the magnify dialog title', () => {
    const w = mountBlock({ title: LONG, options: { magnifyOption: 'modal' } })
    const holder = w.get('.dialog span')

    expect(holder.text()).toBe(LONG)
    expect(holder.classes()).toContain('whitespace-normal')
    expect(holder.classes()).not.toContain('truncate')
  })
})

// The card is the console's panel; `style.wrap.kind` picks how much of it is
// drawn, and a kind it does not know is a card.
describe('PageBlock appearance', () => {
  const root = w => w.get('.page-block')

  for (const [kind, drawn, classes] of [
    ['card', 'card', ['bg-surface', 'border-surface']],
    ['borderless', 'borderless', ['bg-surface', 'border-transparent']],
    ['outline', 'outline', ['bg-transparent', 'border-surface']],
    ['plain', 'plain', ['bg-transparent', 'border-transparent']],
    [undefined, 'card', ['bg-surface', 'border-surface']],
    ['legacy', 'card', ['bg-surface', 'border-surface']],
  ]) {
    it(`draws ${JSON.stringify(kind)} as ${drawn}`, () => {
      const w = mountBlock({ title: 'T', style: { wrap: { kind } } })

      expect(root(w).attributes('data-appearance')).toBe(drawn)
      expect(root(w).classes()).toEqual(
        expect.arrayContaining(['rounded-xl', 'border', ...classes]),
      )
    })
  }

  it('no longer reads the old border setting', () => {
    const w = mountBlock({
      title: 'T',
      style: { wrap: { kind: 'card' }, border: { enabled: false } },
    })

    expect(root(w).classes()).toContain('border-surface')
  })
})

// The header's icon tile is the block's own: drawn only for an icon it has,
// in its colour, muted without one.
describe('PageBlock icon', () => {
  const tile = w => w.findComponent({ name: 'CIconTile' })

  it('draws no tile for a block without an icon', () => {
    const w = mountBlock({ title: 'Accounts' })

    expect(tile(w).exists()).toBe(false)
  })

  it('draws the icon in its colour', () => {
    const w = mountBlock({ title: 'Open pipeline', meta: { icon: 'pi pi-wallet', color: 'blue' } })

    expect(tile(w).props()).toEqual(
      expect.objectContaining({ icon: 'pi pi-wallet', hue: 'blue', tile: 'soft' }),
    )
  })

  it('mutes an icon without a colour', () => {
    const w = mountBlock({ title: 'T', meta: { icon: 'pi pi-wallet' } })

    expect(tile(w).props('hue')).toBe('gray')
  })

  it('draws the header for an icon alone', () => {
    const w = mountBlock({ meta: { icon: 'pi pi-wallet' } })

    expect(w.find('[data-block-part="header"]').exists()).toBe(true)
  })

  it('draws no header without a title, an icon or a button', () => {
    const w = mountBlock({})

    expect(w.find('[data-block-part="header"]').exists()).toBe(false)
  })

  it('names the card by its title', () => {
    const w = mountBlock({ title: 'Accounts' })
    const id = w.get('.page-block').attributes('aria-labelledby')

    expect(w.get('[data-block-part="title"]').attributes('id')).toBe(id)
  })
})
