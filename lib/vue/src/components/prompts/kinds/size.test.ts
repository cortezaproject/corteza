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

// A prompt's buttons are small, in a toast card and in the dialog alike.
describe('prompt kind buttons', () => {
  for (const [name, kind] of Object.entries({
    CPromptAlert,
    CPromptChoice,
    CPromptInput,
    CPromptOptions,
  })) {
    it(`${name} has only small buttons`, () => {
      const sizes = mount(kind as any, {
        props: { payload },
        global: {
          stubs: { Button: ButtonStub },
          mocks: { $t: (k: string) => k, $te: () => false },
        },
      })
        .findAll('button')
        .map(b => b.attributes('data-size'))
      expect(sizes.length).toBeGreaterThan(0)
      expect(sizes.every(s => s === 'small')).toBe(true)
    })
  }
})
