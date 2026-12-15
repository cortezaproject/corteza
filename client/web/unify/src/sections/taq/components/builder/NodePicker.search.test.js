import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

// Searching lists every match across all groups at once, each group under its own
// heading; a group narrows the list to its matches, the arrow keys and Enter pick
// from it (nothing starts highlighted), and branches and loops sit pinned under
// the search box.

const store = { functions: [], triggers: [] }

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  useAutomationStore: () => store,
}))

import NodePicker from './NodePicker.vue'

const sendEmail = {
  ref: 'emailSend',
  kind: 'function',
  groups: ['Email'],
  meta: { short: 'Send email', description: 'Sends an email message' },
}

const recordCreate = {
  ref: 'composeRecordCreate',
  kind: 'function',
  groups: ['Records'],
  meta: { short: 'Create record', description: 'Creates a record and emails nobody' },
}

const recordBlock = {
  ref: 'composeRecordBlock',
  kind: 'function',
  groups: ['Records'],
  meta: { short: 'Block record', description: 'Locks a record' },
  disabled: true,
}

const recordArchive = {
  ref: 'composeRecordArchive',
  kind: 'function',
  groups: ['Records'],
  meta: { short: 'Archive record', description: 'Archives a record' },
}

const loopEach = {
  ref: 'loopEach',
  kind: 'iterator',
  groups: ['Loops'],
  meta: { short: 'For each item', description: 'Runs the loop body once per item' },
}

const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input class="search-input" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

let wrapper

function mountPicker(functions) {
  store.functions = functions
  wrapper = mount(NodePicker, {
    global: {
      mocks: { $t: k => k },
      stubs: {
        IconField: { template: '<div><slot /></div>' },
        InputIcon: true,
        InputText,
        TaqIcon: true,
      },
    },
  })
  return wrapper
}

async function search(query) {
  await wrapper.find('.search-input').setValue(query)
}

function rowLabels() {
  return wrapper.findAll('.node-item').map(n => n.find('.node-title').text())
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('NodePicker — search across groups', () => {
  it('lists matches from two groups at once, each under its group heading', async () => {
    mountPicker([sendEmail, recordCreate, loopEach])

    await search('email')

    // Groups follow their headings: Data (Records) before Interface (Email).
    expect(rowLabels()).toEqual(['Create record', 'Send email'])
    const sections = wrapper.findAll('.node-section')
    expect(sections.map(s => s.find('.node-heading-title').text())).toEqual(['Records', 'Email'])
    expect(sections.map(s => s.findAll('.node-title').map(t => t.text()))).toEqual([
      ['Create record'],
      ['Send email'],
    ])
    expect(wrapper.findAll('.search-group').map(g => g.text())).toEqual(['Records1', 'Email1'])
  })

  it('starts with no row highlighted, so Enter adds nothing until an arrow key moves', async () => {
    mountPicker([sendEmail, recordCreate])

    await search('email')
    expect(wrapper.findAll('.node-item').map(n => n.attributes('aria-selected'))).toEqual([
      'false',
      'false',
    ])

    await wrapper.find('.search-input').trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('select')).toBeUndefined()
    expect(wrapper.find('.search-key-hint').exists()).toBe(true)
  })

  it('ArrowDown twice then Enter picks the second enabled row, and the arrows skip a turned-off one', async () => {
    mountPicker([sendEmail, recordCreate, recordBlock, recordArchive])

    await search('record')
    // A turned-off step is listed after the ones that can be added.
    expect(rowLabels()).toEqual(['Archive record', 'Create record', 'Block record'])

    const input = wrapper.find('.search-input')
    await input.trigger('keydown', { key: 'ArrowDown' })
    expect(wrapper.findAll('.node-item')[0].attributes('aria-selected')).toBe('true')
    await input.trigger('keydown', { key: 'ArrowDown' })

    const second = wrapper.findAll('.node-item')[1]
    expect(second.attributes('aria-selected')).toBe('true')
    expect(second.classes()).toContain('bg-emphasis')

    // Past the last usable row the highlight wraps over the turned-off one.
    await input.trigger('keydown', { key: 'ArrowDown' })
    expect(wrapper.findAll('.node-item')[0].attributes('aria-selected')).toBe('true')
    await input.trigger('keydown', { key: 'ArrowDown' })

    await input.trigger('keydown', { key: 'Enter' })

    expect(wrapper.emitted('select')).toHaveLength(1)
    expect(wrapper.emitted('select')[0][0]).toMatchObject({ ref: 'composeRecordCreate' })
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('ArrowUp from no highlight lands on the last enabled row', async () => {
    mountPicker([recordCreate, recordBlock, recordArchive])

    await search('record')
    await wrapper.find('.search-input').trigger('keydown', { key: 'ArrowUp' })

    expect(wrapper.findAll('.node-item').map(n => n.attributes('aria-selected'))).toEqual([
      'false',
      'true',
      'false',
    ])
  })

  it('a search group narrows the list to its matches, and All results brings every match back', async () => {
    mountPicker([sendEmail, recordCreate])

    await search('email')
    const groups = wrapper.findAll('button.search-group')
    expect(groups).toHaveLength(2)

    await groups[1].trigger('click')
    expect(rowLabels()).toEqual(['Send email'])
    expect(wrapper.findAll('button.search-group')[1].attributes('aria-current')).toBe('true')
    expect(wrapper.find('.search-all').attributes('aria-current')).toBeUndefined()
    expect(wrapper.findAll('.node-section')).toHaveLength(1)

    await wrapper.find('.search-all').trigger('click')
    expect(rowLabels()).toEqual(['Create record', 'Send email'])
    expect(wrapper.find('.search-all').attributes('aria-current')).toBe('true')
    expect(wrapper.find('.search-all').text()).toContain('2')
  })

  it('a narrowed group with no match left falls back to every match', async () => {
    mountPicker([sendEmail, recordCreate])

    await search('email')
    await wrapper.findAll('button.search-group')[1].trigger('click')
    await search('record')

    expect(rowLabels()).toEqual(['Create record'])
    expect(wrapper.find('.search-all').attributes('aria-current')).toBe('true')
  })

  it('Enter on a disabled row adds nothing', async () => {
    mountPicker([recordBlock])

    await search('record')
    await wrapper.find('.search-input').trigger('keydown', { key: 'Enter' })

    expect(wrapper.emitted('select')).toBeUndefined()
  })

  it('a pinned branch button emits the same node as the Branches group item', async () => {
    mountPicker([sendEmail, loopEach])

    const pinnedRefs = wrapper.findAll('.pinned-node').map(b => b.attributes('data-pinned-ref'))
    expect(pinnedRefs).toEqual(['gatewayExclusive', 'gatewayInclusive', 'loopEach'])

    await wrapper.find('[data-pinned-ref="gatewayExclusive"]').trigger('click')

    await wrapper
      .findAll('button')
      .find(b => b.text() === 'builder.nodePicker.categories.branches')
      .trigger('click')
    await wrapper
      .findAll('.node-item')
      .find(n => n.text().includes('builder.nodePicker.nodes.branches.exclusive.label'))
      .trigger('click')

    const [fromPinned, fromGroup] = wrapper.emitted('select').map(e => e[0])
    expect(fromPinned).toMatchObject({ ref: 'gatewayExclusive', type: 'condition' })
    expect(fromPinned).toEqual(fromGroup)
    expect(wrapper.emitted('close')).toHaveLength(2)
  })

  it('shows no pinned row when picking a trigger', () => {
    store.triggers = []
    wrapper = mount(NodePicker, {
      props: { filterCategory: 'trigger' },
      global: {
        mocks: { $t: k => k },
        stubs: { IconField: true, InputIcon: true, InputText: true, TaqIcon: true },
      },
    })
    expect(wrapper.find('.pinned-node').exists()).toBe(false)
  })
})
