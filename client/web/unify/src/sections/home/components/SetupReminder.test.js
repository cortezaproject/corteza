import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k), locale: { value: 'en' } }),
}))

import SetupReminder from './SetupReminder.vue'

const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\')">{{ label }}</button>',
}
const steps = [
  { key: 'aiProvider', essential: true, done: true },
  { key: 'email', essential: true, done: false },
  { key: 'signup', essential: true, done: false },
  { key: 'team', essential: false, done: false },
  { key: 'project', essential: false, done: true },
]
const mountReminder = () =>
  mount(SetupReminder, {
    props: { steps },
    global: { stubs: { Button }, mocks: { $t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) } },
  })

describe('SetupReminder', () => {
  it('counts every step and names only the essential ones still open', () => {
    const w = mountReminder()
    expect(w.find('svg').attributes('aria-label')).toBe(
      'home.setupReminder.progress:{"done":2,"total":5}',
    )
    expect(w.text()).toContain('2/5')
    expect(w.text()).toContain(
      'home.setupReminder.open:{"list":"home.setupReminder.steps.email and home.setupReminder.steps.signup"}',
    )
    expect(w.text()).not.toContain('home.setupReminder.steps.team')
  })

  it('offers the guide and a way to put it off', async () => {
    const w = mountReminder()
    await w.find('[data-test-id="home-setup-reminder-continue"]').trigger('click')
    await w.find('[data-test-id="home-setup-reminder-not-now"]').trigger('click')
    expect(w.emitted('continue')).toHaveLength(1)
    expect(w.emitted('not-now')).toHaveLength(1)
  })
})
