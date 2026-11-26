import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CResourceList from './CResourceList.vue'
import { changedAtField } from '../../composables/useChangedAt'

window.matchMedia =
  window.matchMedia ||
  ((() => ({ matches: false, addEventListener() {}, removeEventListener() {} })) as never)

const at = '2026-03-03T10:00:00Z'
const items = [
  { id: '1', name: 'live', updatedAt: at },
  { id: '2', name: 'gone', deletedAt: at },
  { id: '3', name: 'paused', suspendedAt: at },
  { id: '4', name: 'shelved', archivedAt: at },
]

function mountList(extra = {}) {
  return mount(CResourceList, {
    props: {
      ...extra,
      primaryKey: 'id',
      fields: [{ key: 'name', header: 'Name' }, changedAtField('Last change')],
      items,
      filter: {},
      sorting: {},
      pagination: { total: items.length, limit: 10, page: 1 },
    },
  })
}

describe('CResourceList row state', () => {
  it('marks no row with a state tag', () => {
    expect(mountList().findAll('tbody [data-pc-name="tag"]')).toHaveLength(0)
  })

  it('names the full last-change date on hover', () => {
    const cells = mountList().findAll('tbody [data-changed-at]')
    expect(cells).toHaveLength(items.length)
    expect(cells[0].attributes('title')).toMatch(/Tuesday, March 3, 2026/)
  })

  it('dims only the deleted row', () => {
    const rows = mountList().findAll('tbody tr')
    expect(rows.map(r => r.classes('[&>td]:text-muted-color'))).toEqual([false, true, false, false])
  })

  it('makes a clickable row a hover group, so its icon tile fills as a card does', () => {
    const rows = mountList({ clickable: true }).findAll('tbody tr')
    expect(rows.map(r => r.classes('group'))).toEqual([true, true, true, true])
    expect(
      mountList()
        .findAll('tbody tr')
        .some(r => r.classes('group')),
    ).toBe(false)
  })
})

describe('CResourceList active filters', () => {
  function mountFiltered(filter: Record<string, unknown>) {
    return mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items,
        filter,
        states: ['suspended', 'deleted'],
        filterDefaults: { query: '', suspended: '0', deleted: '0', kind: undefined },
        filterLabels: { kind: { label: 'Kind', value: (v: string) => `is ${v}` } },
        sorting: {},
        pagination: { total: items.length, limit: 10, page: 1 },
      },
    })
  }

  const chipsOf = (w: ReturnType<typeof mountFiltered>) =>
    w.findAll('[data-test-id="active-filters"] [data-pc-name="chip"]')

  it('shows no bar while the status is Active and nothing else is set', () => {
    const w = mountFiltered({ query: 'searching', suspended: '0', deleted: '0' })
    expect(w.find('[data-test-id="active-filters"]').exists()).toBe(false)
  })

  it('shows the status as one chip with its row-state tag', () => {
    const w = mountFiltered({ query: '', suspended: '1', deleted: '2' })
    const chips = chipsOf(w)
    expect(chips).toHaveLength(1)
    expect(chips[0].find('span').text()).toBe('general.resourceList.status.label')
    const pill = chips[0].find('[data-pill-part="label"]').element.parentElement!
    expect(pill.textContent?.trim()).toBe('general.resourceList.state.deleted')
    expect(pill.getAttribute('data-tone')).toBe('rose')
  })

  it('shows other labelled filters beside it', () => {
    const w = mountFiltered({ suspended: '2', deleted: '0', kind: 'bot' })
    const custom = chipsOf(w)[1]
      .findAll('span:not([data-pc-section])')
      .map(s => s.text())
    expect(custom).toEqual(['Kind', 'is bot'])
  })

  it('lets the screen render the value of a labelled filter', () => {
    const w = mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items,
        filter: { kind: 'bot' },
        filterDefaults: { kind: undefined },
        filterLabels: { kind: { label: 'Kind', value: (v: string) => `is ${v}` } },
        sorting: {},
        pagination: { total: items.length, limit: 10, page: 1 },
      },
      slots: {
        'filter-chip-kind': `<template #filter-chip-kind="{ value, text }"><b data-test-id="own">{{ value }} / {{ text }}</b></template>`,
      },
    })
    const chip = chipsOf(w)[0]
    expect(chip.find('[data-test-id="own"]').text()).toBe('bot / is bot')
    expect(chip.text()).not.toContain('is bot is bot')
  })

  it('puts a removed status back to Active, and reset clears everything', async () => {
    const w = mountFiltered({ query: 'q', suspended: '1', deleted: '2', kind: 'bot' })
    await w.find('[data-pc-name="chip"] [data-pc-section="removeicon"]').trigger('click')
    expect(w.emitted('update:filter')?.[0]).toEqual([{ suspended: '0', deleted: '0' }])
    await w.find('[data-test-id="active-filters"] button').trigger('click')
    expect(w.emitted('update:filter')?.[1]).toEqual([
      { suspended: '0', deleted: '0', kind: undefined },
    ])
  })
})

describe('CResourceList heading', () => {
  function mountHeaded(props: Record<string, unknown>) {
    return mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items,
        filter: {},
        sorting: {},
        pagination: { total: items.length, limit: 10, page: 1 },
        ...props,
      },
    })
  }

  it('shows icon, title and description above the toolbar', () => {
    const intro = mountHeaded({
      icon: 'pi pi-users',
      title: 'Users',
      description: 'Every account that can sign in.',
    }).find('[data-page-part="head"]')
    expect(intro.find('[data-page-part="icon"] i').classes()).toContain('pi-users')
    expect(intro.find('[data-page-part="title"]').text()).toBe('Users')
    expect(intro.find('[data-page-part="description"]').text()).toBe(
      'Every account that can sign in.',
    )
    // The tile stays at the top while a wrapped description runs below it; a
    // title shorter than the tile centers on the tile's height.
    expect(intro.classes()).toContain('items-start')
    expect([...intro.find('[data-page-part="title"]').element.parentElement!.classList]).toEqual(
      expect.arrayContaining(['min-h-10', 'justify-center']),
    )
  })

  it('has no heading without a title', () => {
    const list = mountHeaded({ icon: 'pi pi-users', description: 'Unused' })
    expect(list.find('[data-page-part="head"]').exists()).toBe(false)
    expect(list.find('input').exists()).toBe(true)
  })
})

describe('CResourceList header actions', () => {
  it('puts the actions slot in the header, apart from the toolbar', () => {
    const w = mount(CResourceList, {
      props: {
        primaryKey: 'id',
        title: 'Things',
        fields: [{ key: 'name', header: 'Name' }],
        items,
        filter: {},
        sorting: {},
        pagination: { total: items.length, limit: 10, page: 1 },
      },
      slots: { actions: '<button data-test-id="view-switch">Cards</button>' },
    })
    expect(w.find('[data-page-part="actions"] [data-test-id="view-switch"]').exists()).toBe(true)
    expect(w.find('[data-page-part="toolbar"] [data-test-id="view-switch"]').exists()).toBe(false)
  })
})

describe('CResourceList count without a total', () => {
  function footer(pagination: Record<string, unknown>) {
    return mount(CResourceList, {
      props: {
        primaryKey: 'id',
        fields: [{ key: 'name', header: 'Name' }],
        items,
        filter: {},
        sorting: {},
        pagination,
      },
    })
      .find('[data-pc-section="footer"]')
      .text()
  }

  it('names the rows of the page shown', () => {
    expect(footer({ limit: 4, page: 3, nextPage: 'next', prevPage: 'prev' })).toContain('9–12')
  })

  it('keeps the count of a list that has one', () => {
    expect(footer({ total: 4, limit: 10, page: 1 })).toContain('1 - 4 of 4')
  })

  it('adds the classes rowClass gives a row to that row only', () => {
    const rows = mountList({
      rowClass: (row: { name: string }) => (row.name === 'live' ? 'bg-primary/5' : ''),
    }).findAll('tbody tr')
    expect(rows[0].classes()).toContain('bg-primary/5')
    expect(rows[1].classes()).not.toContain('bg-primary/5')
  })
})
