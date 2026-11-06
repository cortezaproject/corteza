import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

const asked = []
vi.mock('@planetcrust/human-vue', () => ({
  components: { CStepNumber: { props: ['n', 'state'], template: '<span />' } },
  useConfirmDelete: () => ({ confirmDelete: opts => asked.push(opts) }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import SetupChecklist from './SetupChecklist.vue'

const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\')">{{ label }}</button>',
}
const steps = [{ key: 'email', essential: true, done: false }]

describe('SetupChecklist', () => {
  it('hides only once the person confirms it is for good', async () => {
    const w = mount(SetupChecklist, {
      props: { steps },
      global: { stubs: { Button }, mocks: { $t: k => k } },
    })
    asked.length = 0
    await w.find('[data-test-id="home-setup-hide"]').trigger('click')

    expect(asked).toHaveLength(1)
    expect(asked[0].header).toBe('home.setup.hideConfirm.title')
    expect(asked[0].message).toBe('home.setup.hideConfirm.message')
    expect(w.emitted('hide')).toBeUndefined()

    asked[0].onConfirm()
    expect(w.emitted('hide')).toHaveLength(1)
  })
})
