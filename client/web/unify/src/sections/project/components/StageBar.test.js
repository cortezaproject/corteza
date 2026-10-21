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

// A step reads done once every approval gate on its stage is signed, and
// carries a mark while one waits; the trailing button follows the version's
// state.
describe('StageBar', () => {
  it('marks a step done by its sign-off, not by its position', () => {
    const wrapper = mountBar({
      current: 'govern',
      signoff: { setup: 'signed', context: 'awaiting', build: 'not-requested', comply: 'signed' },
    })
    expect(stateOf(wrapper, 'setup')).toBe('done')
    expect(stateOf(wrapper, 'context')).toBe('ahead')
    expect(stateOf(wrapper, 'build')).toBe('ahead')
    expect(stateOf(wrapper, 'govern')).toBe('active')
    expect(stateOf(wrapper, 'comply')).toBe('done')
    expect(wrapper.get('[data-test-id="stage-context"] i').classes()).toContain('pi-clock')
  })

  // Steps 1–3 and 4–6 sit in two panels; the one holding the current step is
  // tinted, and neither is while Publish or the change log is open.
  it('groups the steps into two phases and marks the current one', () => {
    const phaseOf = (wrapper, key) =>
      wrapper.get(`[data-test-id="stage-phase-${key}"]`).attributes('data-state')
    const build = mountBar({ current: 'build' })
    expect(
      build
        .findAll('[data-test-id="stage-phase-define"] [data-test-id^="stage-"][data-state]')
        .map(b => b.attributes('data-test-id')),
    ).toEqual(['stage-setup', 'stage-context', 'stage-build'])
    expect(phaseOf(build, 'define')).toBe('active')
    expect(phaseOf(build, 'govern')).toBe('idle')
    expect(phaseOf(mountBar({ current: 'manage' }), 'govern')).toBe('active')
    const publish = mountBar({ current: 'publish', canPublish: true })
    expect([phaseOf(publish, 'define'), phaseOf(publish, 'govern')]).toEqual(['idle', 'idle'])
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

  // Below lg the phases give way to one row of six step circles, the current
  // step named above them; the circles carry the same states and emit alike.
  it('offers the six steps as a compact row naming the current one', async () => {
    const wrapper = mountBar({ current: 'build', signoff: { context: 'signed' } })
    const compact = wrapper.get('[data-test-id="stage-compact"]')
    const circles = compact.findAll('[data-test-id^="stage-compact-"]')
    expect(circles.map(c => c.attributes('data-state'))).toEqual([
      'ahead',
      'done',
      'active',
      'ahead',
      'ahead',
      'ahead',
    ])
    expect(circles[2].attributes('aria-current')).toBe('step')
    const named = compact.element.firstElementChild
    expect(named.dataset.testId).toBe('stage-current')
    expect(named.textContent).toContain('project.console.stages.build')
    await wrapper.get('[data-test-id="stage-compact-manage"]').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['manage']])
  })
})
