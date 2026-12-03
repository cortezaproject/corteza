import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { mount } from '@vue/test-utils'
import { load } from 'js-yaml'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import CRecordChangeView from './CRecordChangeView.vue'
import { parseRecordChange } from './recordChange'

const mcpApp = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/mcpApp.yaml'), 'utf8'),
) as Record<string, unknown>
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { mcpApp } } })

const stage = {
  name: 'stage',
  label: 'Stage',
  kind: 'Select',
  options: [
    { value: 'proposal', text: 'Proposal' },
    { value: 'negotiation', text: 'Negotiation' },
  ],
}

// Moving Brightline — POS refresh to Negotiation, as the server previews it.
const brightline = (extra: object = {}) => ({
  module: { name: 'Opportunities' },
  title: 'Brightline — POS refresh',
  fields: [
    stage,
    { name: 'amount', label: 'Amount', kind: 'Number' },
    { name: 'owner', label: 'Owner', kind: 'User' },
    { name: 'close_date', label: 'Close date', kind: 'DateTime', options: { onlyDate: true } },
  ],
  now: { stage: 'proposal', amount: '92000', owner: '1', close_date: '2026-10-15' },
  after: { stage: 'negotiation', amount: '87400', owner: '2' },
  refs: { '1': 'Maja Novak', '2': 'Ana Kos' },
  unchanged: 3,
  ...extra,
})

const draw = (preview: object) =>
  mount(CRecordChangeView, {
    props: { change: parseRecordChange(preview)! },
    global: { plugins: [i18n, [PrimeVue, { unstyled: true }]] },
  })

const rows = (w: ReturnType<typeof draw>) =>
  w.findAll('[data-test-id="chat-view-change-row"]').map(r => r.findAll('td').map(c => c.text()))

describe('CRecordChangeView', () => {
  it('lists each change, now and after, in the record page words', () => {
    const w = draw(brightline())
    expect(rows(w)).toEqual([
      ['Stage', 'Proposal', 'Negotiation'],
      ['Amount', '92,000', '87,400'],
      ['Owner', 'Maja Novak', 'Ana Kos'],
      ['Close date', expect.stringMatching(/2026|10\/15|15/), '—'],
    ])
    expect(w.find('[data-test-id="chat-view-change-summary"]').text()).toBe(
      '4 fields change. The other 3 stay as they are.',
    )
    expect(w.find('[data-test-id="chat-view-change-more"]').exists()).toBe(false)
  })

  it('folds past four rows and shows them on request', async () => {
    const extra = ['a', 'b'].map(n => ({ name: n, label: n.toUpperCase(), kind: 'String' }))
    const w = draw(
      brightline({
        fields: [...brightline().fields, ...extra],
        after: { ...brightline().after, a: 'x', b: 'y' },
      }),
    )
    expect(rows(w)).toHaveLength(4)
    const more = w.find('[data-test-id="chat-view-change-more"]')
    expect(more.text()).toBe('Show 2 more')
    await more.trigger('click')
    expect(rows(w)).toHaveLength(6)
    expect(w.find('[data-test-id="chat-view-change-more"]').exists()).toBe(false)
  })

  it('says so when nothing would change', () => {
    const w = draw(brightline({ fields: [], now: {}, after: {}, unchanged: 7 }))
    expect(w.find('table').exists()).toBe(false)
    expect(w.text()).toBe('Nothing changes. Every value sent is already set.')
  })

  // The Account moves to a record the reader may open; the Owner moves from
  // Maja Novak, whom they see but may not edit, to a person they cannot see.
  it('draws Record and User values as compact link chips, never an ID', async () => {
    const w = draw(
      brightline({
        fields: [
          { name: 'account', label: 'Account', kind: 'Record' },
          { name: 'owner', label: 'Owner', kind: 'User' },
        ],
        now: { account: '11', owner: '1' },
        after: { account: '12', owner: '99' },
        refs: { '11': 'Brightline Retail', '12': 'Brightline Group', '1': 'Maja Novak' },
        references: {
          '11': {
            url: '/account/11',
            status: 'Customer',
            statusStyle: { backgroundColor: '#e3f4ee' },
          },
          '12': { url: '/account/12' },
          '1': {},
        },
      }),
    )
    const chips = w.findAll('[data-testid="link-chip"]')
    expect(chips).toHaveLength(4)
    expect(chips.every(c => c.classes('link-chip-compact'))).toBe(true)
    expect(w.find('[data-testid="link-chip-status"]').exists()).toBe(false)

    const [account, owner] = w.findAll('[data-test-id="chat-view-change-row"]')
    const now = account.find('[data-test-id="chat-view-change-now"] a.link-chip')
    expect(now.attributes('href')).toBe('/account/11')
    expect(now.text()).toBe('Brightline Retail')
    const after = account.find('[data-test-id="chat-view-change-after"] a.link-chip')
    expect(after.attributes('href')).toBe('/account/12')

    expect(
      owner.find('[data-test-id="chat-view-change-now"] [data-testid="link-chip"]').element.tagName,
    ).toBe('SPAN')
    const gone = owner.find('[data-test-id="chat-view-change-after"] [data-testid="link-chip"]')
    expect(gone.classes('link-chip-muted')).toBe(true)
    expect(gone.text()).not.toMatch(/99/)

    await after.trigger('click')
    expect(w.emitted('open')).toEqual([['/account/12']])
  })

  it('reads only a record change', () => {
    expect(parseRecordChange(undefined)).toBeNull()
    expect(parseRecordChange({ title: 'x' })).toBeNull()
    expect(parseRecordChange(brightline())?.module).toBe('Opportunities')
    expect(parseRecordChange(brightline())?.references).toEqual({})
  })
})
