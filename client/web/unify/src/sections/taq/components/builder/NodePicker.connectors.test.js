import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

// An installed connector's steps sit under the Connectors heading, after the
// built-ins, one category per connector, apart from a built-in category of
// the same name; its tiles show its logo, or its initial without one, with
// each step's own glyph as a badge.

const store = { functions: [], triggers: [] }

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@planetcrust/human-vue', () => ({ useAutomationStore: () => store }))

import NodePicker from './NodePicker.vue'

const gmail = { type: 'brand', value: 'gmail' }
const link = { type: 'name', value: 'link' }
const fn = (ref, group, short, icon, groupIcon) => ({
  ref,
  kind: 'function',
  groups: [group],
  groupIcon,
  meta: { short, description: '', icon: { type: 'name', value: icon } },
})

let wrapper

function mountPicker() {
  store.functions = [
    fn('emailSend', 'Email', 'Send email', 'send'),
    fn('logInfo', 'Logging', 'Log info', 'info-circle'),
    fn('conn_1_send', 'Gmail', 'Send Email', 'send', gmail),
    fn('conn_1_find', 'Gmail', 'Find Email', 'search', gmail),
    fn('conn_2_find', 'Acme CRM', 'Find Contact', 'search', link),
    fn('conn_3_post', 'Email', 'Post mail', 'send', link),
  ]
  wrapper = mount(NodePicker, {
    global: {
      mocks: { $t: k => k },
      stubs: { IconField: { template: '<div><slot /></div>' }, InputIcon: true, InputText: true },
    },
  })
  return wrapper
}

const headings = () => wrapper.findAll('.picker-heading').map(h => h.attributes('data-heading'))
const labelOf = b => b.find('span.break-words').text()
const catsUnder = key => wrapper.findAll(`[data-heading="${key}"] .picker-category`).map(labelOf)

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('NodePicker — connectors', () => {
  it('lists connectors under their own heading, after the built-ins', () => {
    mountPicker()
    expect(headings()).toEqual(['interface', 'automation', 'connectors', 'housekeeping'])
    expect(catsUnder('connectors')).toEqual(['Acme CRM', 'Email', 'Gmail'])
    expect(catsUnder('interface')).toEqual(['Email'])
  })

  it("draws a connector's category with its logo, or its initial without one", () => {
    mountPicker()
    const cat = label =>
      wrapper
        .findAll('[data-heading="connectors"] .picker-category')
        .find(b => labelOf(b) === label)
    expect(cat('Gmail').find('[data-taq-tile]').attributes('data-taq-tile')).toBe('logo')
    expect(cat('Gmail').find('img').attributes('src')).toContain('gmail')
    expect(cat('Acme CRM').find('[data-taq-tile]').attributes('data-taq-tile')).toBe('initial')
    expect(cat('Acme CRM').find('[data-taq-initial]').text()).toBe('A')
    expect(cat('Gmail').find('[data-taq-badge]').exists()).toBe(false)
  })

  it("badges each of a connector's steps with its own glyph", async () => {
    mountPicker()
    await wrapper
      .findAll('[data-heading="connectors"] .picker-category')
      .find(b => labelOf(b) === 'Gmail')
      .trigger('click')
    const rows = wrapper.findAll('.node-item')
    expect(rows.map(r => r.find('.node-title').text())).toEqual(['Find Email', 'Send Email'])
    expect(rows.map(r => r.find('[data-taq-tile]').attributes('data-taq-tile'))).toEqual([
      'logo',
      'logo',
    ])
    expect(
      rows.map(r =>
        r
          .find('[data-taq-badge] i')
          .classes()
          .find(c => c.startsWith('pi-')),
      ),
    ).toEqual(['pi-search', 'pi-send'])
  })
})
