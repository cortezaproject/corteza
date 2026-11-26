import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import AttentionList from './AttentionList.vue'

const failed = {
  id: '1',
  kind: 'log',
  at: '2026-11-21T11:02:00Z',
  title: 'Agent lookup',
  raw: {
    actionID: '1',
    timestamp: '2026-11-21T11:02:00Z',
    resource: 'corteza::system:agent/9',
    action: 'lookup',
    description: 'looked up agent',
    error: 'agent not found',
    actorID: '42',
  },
}
const done = {
  id: '2',
  kind: 'log',
  at: '2026-11-21T17:44:00Z',
  title: 'Module reload DAL models',
  raw: {
    actionID: '2',
    timestamp: '2026-11-21T17:44:00Z',
    resource: 'corteza::compose:module/5/7',
    action: 'reloadDALModels',
    description: 'reloaded DAL models',
    actorID: '0',
  },
}

const mountList = props =>
  mount(AttentionList, {
    props: {
      items: [failed, done],
      actorName: id => (id === '42' ? 'Dana Protect' : ''),
      ...props,
    },
    global: {
      plugins: [
        createI18n({
          legacy: false,
          locale: 'en',
          missingWarn: false,
          messages: { en: { dashboard: { runs: { failed: 'Failed' } } } },
        }),
      ],
      // the app registers PrimeVue's Button globally, as `Button`
      components: { Button: { template: '<b data-pc-name="button"><slot /></b>' } },
      stubs: {
        CUserAvatar: { props: ['userID', 'name'], template: '<em data-avatar>{{ name }}</em>' },
      },
      directives: { tooltip: {} },
    },
  })

describe('attention list', () => {
  it('draws each item as an Event log row inside a native button', () => {
    const w = mountList()
    const buttons = w.findAll('li > button')
    expect(buttons).toHaveLength(2)
    expect(w.find('[data-pc-name="button"]').exists()).toBe(false)
    expect(buttons[0].text()).toContain('Agent lookup')
    expect(buttons[0].text()).toContain('agent not found')
  })

  it('badges only the failed row and names who acted', () => {
    const w = mountList()
    const rows = w.findAll('[data-dashboard-part="row"]')
    expect(rows[0].find('[data-dashboard-part="row-failed"]').exists()).toBe(true)
    expect(rows[1].find('[data-dashboard-part="row-failed"]').exists()).toBe(false)
    expect(rows[0].text()).toContain('Dana Protect')
    expect(rows[1].find('[data-avatar]').exists()).toBe(false)
  })

  it('opens the clicked item', async () => {
    const w = mountList()
    await w.findAll('li > button')[1].trigger('click')
    expect(w.emitted('select')[0][0]).toEqual(done)
  })

  it('says so when there is nothing to list', () => {
    const w = mountList({ items: [], emptyText: 'Nothing needs attention' })
    expect(w.text()).toBe('Nothing needs attention')
  })
})
