import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import VersionLockNotice from './VersionLockNotice.vue'

const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button v-bind="$attrs" @click="$emit(\'click\')">{{ label }}</button>',
}
const CNotice = { template: '<div v-bind="$attrs"><slot /><slot name="action" /></div>' }

const t = (k, p = {}) => `${k}${Object.keys(p).length ? ' ' + JSON.stringify(p) : ''}`
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t }) }))

const mountNotice = props =>
  mount(VersionLockNotice, {
    props,
    global: { mocks: { $t: t }, stubs: { Button, CNotice } },
  })

const open = '[data-test-id="read-only-open-draft"]'
const start = '[data-test-id="read-only-start-draft"]'

describe('VersionLockNotice', () => {
  it('names a live version and the draft its changes go into', () => {
    const wrapper = mountNotice({ label: 'v1', state: 'active', draft: 'v2' })
    expect(wrapper.text()).toContain(
      'project.console.readOnly.active {"version":"v1"} project.console.readOnly.toDraft {"draft":"v2"}',
    )
    expect(wrapper.get(open).text()).toBe('project.console.readOnly.openDraft {"draft":"v2"}')
  })

  it('names an archived version as archived', () => {
    const wrapper = mountNotice({ label: 'v1', state: 'archive', draft: 'v3' })
    expect(wrapper.text()).toContain('project.console.readOnly.archive {"version":"v1"}')
  })

  it('offers no draft when the chain has none', () => {
    const wrapper = mountNotice({ label: 'v1', state: 'active' })
    expect(wrapper.find(open).exists()).toBe(false)
    expect(wrapper.find(start).exists()).toBe(false)
    expect(wrapper.text()).not.toContain('toDraft')
  })

  it('offers to start the next draft when the chain has none', async () => {
    const wrapper = mountNotice({ label: 'v1', state: 'active', start: 'v2' })
    expect(wrapper.find(open).exists()).toBe(false)
    expect(wrapper.get(start).text()).toBe('project.console.version.start {"version":"v2"}')

    await wrapper.get(start).trigger('click')
    expect(wrapper.emitted('start-draft')).toHaveLength(1)
  })

  it('opens the draft there is rather than starting another', () => {
    const wrapper = mountNotice({ label: 'v1', state: 'active', draft: 'v2', start: 'v2' })
    expect(wrapper.find(open).exists()).toBe(true)
    expect(wrapper.find(start).exists()).toBe(false)
  })

  it('asks to open the draft from the button', async () => {
    const wrapper = mountNotice({ label: 'v1', state: 'active', draft: 'v2' })
    await wrapper.get(open).trigger('click')
    expect(wrapper.emitted('open-draft')).toHaveLength(1)
  })
})
