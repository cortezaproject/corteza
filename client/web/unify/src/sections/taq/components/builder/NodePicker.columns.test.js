import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

// The picker lays its cards out in a grid, two to a row once its pane has the
// room, under a heading: the open group's tile, name and count of triggers or
// steps, or, while searching, the count of matches for the query.

const HERE = dirname(fileURLToPath(import.meta.url))
const store = { functions: [], triggers: [] }

const t = (k, arg) => (arg === undefined ? k : `${k}(${JSON.stringify(arg)})`)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t }) }))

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

const trigger = (eventType, group, short) => ({
  resourceType: 'compose:record',
  eventType,
  groups: [group],
  meta: { short, description: '' },
})

const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input class="search-input" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

let wrapper

function mountPicker(filterCategory = null) {
  store.functions = [
    fn('recordCreate', 'Records', 'Create record', 'plus'),
    fn('recordDelete', 'Records', 'Delete record', 'trash'),
    fn('recordUpdate', 'Records', 'Update record', 'pencil'),
    fn('usersCreate', 'Users', 'Create user', 'user-plus'),
  ]
  store.triggers = [
    trigger('afterCreate', 'Records', 'After Record Create'),
    trigger('afterDelete', 'Records', 'After Record Delete'),
  ]
  wrapper = mount(NodePicker, {
    props: { filterCategory },
    global: {
      mocks: { $t: t },
      stubs: { IconField: { template: '<div><slot /></div>' }, InputIcon: true, InputText },
    },
  })
  return wrapper
}

const heading = () => wrapper.find('.node-heading')

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('NodePicker — card grid and heading', () => {
  it('lays the cards out in the grid', () => {
    mountPicker()
    const grid = wrapper.find('[role="listbox"]')
    expect(grid.classes()).toContain('node-grid')
    expect(grid.findAll('.node-item').length).toBe(3)
  })

  it('goes to two columns only once its pane is 36rem wide', () => {
    const source = readFileSync(join(HERE, 'NodePicker.vue'), 'utf8')
    const style = source.slice(source.indexOf('<style scoped>'))
    expect(style).toMatch(/\.node-pane\s*{\s*container-type:\s*inline-size;/)
    expect(style).toMatch(/\.node-grid\s*{\s*grid-template-columns:\s*minmax\(0, 1fr\);/)
    expect(style).toMatch(
      /@container \(min-width: 36rem\)\s*{\s*\.node-grid\s*{\s*grid-template-columns:\s*repeat\(2, minmax\(0, 1fr\)\);/,
    )
  })

  it('heads the open group with its tile, name and count of steps', () => {
    mountPicker()
    expect(heading().find('[data-taq-tile]').exists()).toBe(true)
    expect(heading().find('.node-heading-title').text()).toBe('Records')
    expect(heading().find('.node-heading-count').text()).toBe('builder.nodePicker.count.steps(3)')
  })

  it('counts triggers in the trigger picker', () => {
    mountPicker('trigger')
    expect(heading().find('.node-heading-title').text()).toBe('Records')
    expect(heading().find('.node-heading-count').text()).toBe(
      'builder.nodePicker.count.triggers(2)',
    )
  })

  it('heads a search with its match count and query, without a tile', async () => {
    mountPicker()
    await wrapper.find('.search-input').setValue('  create ')
    expect(heading().find('[data-taq-tile]').exists()).toBe(false)
    expect(heading().find('.node-heading-title').text()).toBe('builder.nodePicker.count.matches(2)')
    expect(heading().find('.node-heading-count').text()).toBe(
      'builder.nodePicker.count.forQuery({"query":"create"})',
    )
  })

  it('shows no heading when nothing matches', async () => {
    mountPicker()
    await wrapper.find('.search-input').setValue('nothing like this')
    expect(heading().exists()).toBe(false)
  })
})
