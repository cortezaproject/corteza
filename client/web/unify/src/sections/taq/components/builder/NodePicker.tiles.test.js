import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

// The picker lists its categories under the console's concern headings, each
// as a tile in its heading's hue: soft at rest, solid for the active category
// and the highlighted step; a browsed category opens with no step highlighted.

const store = { functions: [], triggers: [] }

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  useAutomationStore: () => store,
}))

import NodePicker from './NodePicker.vue'

const fn = (ref, group, short, icon) => ({
  ref,
  kind: 'function',
  groups: [group],
  meta: { short, description: '', icon: { type: 'name', value: icon } },
})

const FUNCTIONS = [
  fn('emailSend', 'Email', 'Send email', 'send'),
  fn('recordCreate', 'Records', 'Create record', 'plus'),
  fn('recordDelete', 'Records', 'Delete record', 'trash'),
  fn('usersCreate', 'Users', 'Create user', 'user-plus'),
  fn('logInfo', 'Logging', 'Log info', 'info-circle'),
  fn('remindersCreate', 'Reminders', 'Create reminder', 'calendar-plus'),
  fn('templatesRender', 'Templates', 'Render template', 'eye'),
]

const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input class="search-input" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

let wrapper

function mountPicker() {
  store.functions = FUNCTIONS
  wrapper = mount(NodePicker, {
    global: {
      mocks: { $t: k => k },
      stubs: { IconField: { template: '<div><slot /></div>' }, InputIcon: true, InputText },
    },
  })
  return wrapper
}

const headings = () => wrapper.findAll('.picker-heading').map(h => h.attributes('data-heading'))
const tileOf = el => el.find('[data-taq-tile]')
const category = label => wrapper.findAll('.picker-category').find(b => b.text() === label)

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('NodePicker — concern headings and tiles', () => {
  it('lists headings and their categories most used first', () => {
    mountPicker()
    expect(headings()).toEqual(['data', 'interface', 'automation', 'access', 'housekeeping'])
    expect(wrapper.find('[data-heading="data"] h3').text()).toBe('builder.nodePicker.headings.data')
  })

  it("lists a heading's categories by usage, not by name", () => {
    mountPicker()
    const interfaceCats = wrapper
      .findAll('[data-heading="interface"] .picker-category')
      .map(b => b.text())
    expect(interfaceCats).toEqual(['Email', 'Templates', 'Reminders'])
  })

  it('fills the active category tile and leaves the rest soft', async () => {
    mountPicker()
    // The first category listed, Records under Data, starts active.
    expect(tileOf(category('Records')).attributes('data-taq-tile')).toBe('solid')
    expect(tileOf(category('Email')).attributes('data-taq-tile')).toBe('soft')

    await category('Email').trigger('click')
    expect(tileOf(category('Email')).attributes('data-taq-tile')).toBe('solid')
    expect(tileOf(category('Records')).attributes('data-taq-tile')).toBe('soft')
    expect(category('Email').attributes('aria-current')).toBe('true')
  })

  it('draws a category and its steps in the heading hue, each step with its own glyph', () => {
    mountPicker()
    const catTile = category('Records').find('[data-icon-tile]')
    expect(catTile.classes()).toContain('bg-indigo-600')
    expect(catTile.find('i').classes()).toContain('pi-table')

    const rows = wrapper.findAll('.node-item')
    expect(
      rows.map(r =>
        r
          .find('[data-icon-tile] i')
          .classes()
          .find(c => c !== 'pi'),
      ),
    ).toEqual(['pi-plus', 'pi-trash'])
    expect(rows[1].find('[data-icon-tile]').classes()).toContain('bg-indigo-100')
  })

  it('opens a category with no step highlighted, and fills the one the pointer is on', async () => {
    mountPicker()
    const rows = wrapper.findAll('.node-item')
    expect(rows.map(r => tileOf(r).attributes('data-taq-tile'))).toEqual(['soft', 'soft'])
    expect(rows.map(r => r.attributes('aria-selected'))).toEqual(['false', 'false'])

    // The first event only places the pointer: a dialog that opens under a
    // resting pointer gets one, and it highlights nothing.
    await rows[1].trigger('mousemove', { clientX: 10, clientY: 10 })
    expect(rows.map(r => tileOf(r).attributes('data-taq-tile'))).toEqual(['soft', 'soft'])
    await rows[1].trigger('mousemove', { clientX: 10, clientY: 10 })
    expect(rows.map(r => tileOf(r).attributes('data-taq-tile'))).toEqual(['soft', 'soft'])

    await rows[1].trigger('mousemove', { clientX: 12, clientY: 10 })
    expect(rows.map(r => tileOf(r).attributes('data-taq-tile'))).toEqual(['soft', 'solid'])
  })

  it('starts a search with no match highlighted, and fills the one an arrow key lands on', async () => {
    mountPicker()
    const input = wrapper.find('.search-input')
    await input.setValue('create')
    const tiles = () =>
      wrapper.findAll('.node-item').map(r => tileOf(r).attributes('data-taq-tile'))
    expect(tiles()).toEqual(['soft', 'soft', 'soft'])

    await input.trigger('keydown', { key: 'ArrowDown' })
    expect(tiles()).toEqual(['solid', 'soft', 'soft'])
  })

  it('keeps the headings while searching', async () => {
    mountPicker()
    await wrapper.find('.search-input').setValue('create')
    expect(headings()).toEqual(['data', 'interface', 'access'])
    expect(wrapper.findAll('.search-group').map(g => g.text())).toEqual([
      'Records1',
      'Reminders1',
      'Users1',
    ])
  })
})
