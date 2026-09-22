import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { STAGES } from '../config/stages'
import StageBar from './StageBar.vue'

const Button = {
  props: ['label'],
  template: '<button v-bind="$attrs">{{ label }}</button>',
}

const mountBar = props =>
  mount(StageBar, {
    props: { stages: STAGES, ...props },
    global: { mocks: { $t: k => k }, stubs: { Button } },
  })

const stateOf = (wrapper, key) =>
  wrapper.get(`[data-test-id="stage-${key}"]`).attributes('data-state')

// Steps before the current one read as done, except Setup, which stays
// editable throughout; the trailing button follows the version's state.
describe('StageBar', () => {
  it('marks earlier steps done and later ones ahead, never Setup', () => {
    const wrapper = mountBar({ current: 'govern' })
    expect(stateOf(wrapper, 'setup')).toBe('ahead')
    expect(stateOf(wrapper, 'context')).toBe('done')
    expect(stateOf(wrapper, 'build')).toBe('done')
    expect(stateOf(wrapper, 'govern')).toBe('active')
    expect(stateOf(wrapper, 'manage')).toBe('ahead')
    expect(stateOf(wrapper, 'comply')).toBe('ahead')
  })

  it('offers Publish on a draft and Change log otherwise', () => {
    expect(
      mountBar({ current: 'setup', canPublish: true })
        .find('[data-test-id="stage-publish"]')
        .exists(),
    ).toBe(true)
    const published = mountBar({ current: 'setup', canPublish: false })
    expect(published.find('[data-test-id="stage-publish"]').exists()).toBe(false)
    expect(published.find('[data-test-id="stage-changelog"]').exists()).toBe(true)
  })

  it('emits the stage key on click', async () => {
    const wrapper = mountBar({ current: 'setup', canPublish: true })
    await wrapper.get('[data-test-id="stage-build"]').trigger('click')
    await wrapper.get('[data-test-id="stage-publish"]').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['build'], ['publish']])
  })
})
