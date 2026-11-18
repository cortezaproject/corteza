import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import VersionPicker from './VersionPicker.vue'

const t = (k, p = {}) => `${k}${Object.keys(p).length ? ' ' + JSON.stringify(p) : ''}`
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t }) }))

const Button = {
  props: ['label'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" @click="$emit(\'click\', $event)">{{ label }}<slot /></button>',
}
const Popover = {
  methods: { toggle() {}, hide() {} },
  template: '<div><slot /></div>',
}

const v1 = { id: '10', label: 'v1', state: 'active', revision: 0 }
const v2 = { id: '11', label: 'v2', state: 'draft', revision: 1 }

const mountPicker = props =>
  mount(VersionPicker, {
    props: { versions: [v2, v1], current: v1, active: true, ...props },
    global: {
      mocks: { $t: t },
      components: { Button, Popover },
      stubs: { StatusPill: true },
    },
  })

const exportRow = '[data-test-id="version-export"]'

describe('VersionPicker', () => {
  it('offers no export unless it is exportable', () => {
    expect(mountPicker().find(exportRow).exists()).toBe(false)
  })

  it('offers to export the open version and asks for it on a click', async () => {
    const w = mountPicker({ exportable: true })
    expect(w.get(exportRow).text()).toBe('project.console.version.export {"version":"v1"}')

    await w.get(exportRow).trigger('click')
    expect(w.emitted('export')).toEqual([[v1]])
  })
})
