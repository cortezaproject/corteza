import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CPromptAlert from './CPromptAlert.vue'
import CPromptChoice from './CPromptChoice.vue'
import CPromptInput from './CPromptInput.vue'
import CPromptOptions from './CPromptOptions.vue'

const ButtonStub = {
  props: { label: String, size: String },
  template: '<button :data-size="size ?? \'default\'">{{ label }}</button>',
}

const v = (value: unknown, type = 'String') => ({ '@value': value, '@type': type })
const payload = { message: v('Go on?'), options: v(['a', 'b'], 'Array'), type: v('select') }

const sizes = (kind: any, size?: string) =>
  mount(kind, {
    props: { payload, ...(size ? { size } : {}) },
    global: { stubs: { Button: ButtonStub }, mocks: { $t: (k: string) => k, $te: () => false } },
  })
    .findAll('button')
    .map(b => b.attributes('data-size'))

// A prompt's buttons are small in a toast card and the default size in the dialog.
describe('prompt kind buttons', () => {
  for (const [name, kind] of Object.entries({
    CPromptAlert,
    CPromptChoice,
    CPromptInput,
    CPromptOptions,
  })) {
    it(`${name} takes the size it is given`, () => {
      const small = sizes(kind, 'small')
      expect(small.length).toBeGreaterThan(0)
      expect(small.every(s => s === 'small')).toBe(true)
      expect(sizes(kind).every(s => s === 'default')).toBe(true)
    })
  }
})
