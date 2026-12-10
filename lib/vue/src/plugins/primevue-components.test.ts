import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, resolveComponent } from 'vue'

// The overlay's enter hook, where PrimeVue moves focus into the search box,
// never runs under jsdom, so these hold the default that turns it on.
function mounted(name: string, props: Record<string, unknown> = {}) {
  let instance: { autoFilterFocus?: boolean } | null = null
  mount(
    defineComponent({
      setup: () => () =>
        h(resolveComponent(name) as never, {
          options: [{ label: 'John Doe' }],
          optionLabel: 'label',
          filter: true,
          ...props,
          ref: (r: unknown) => (instance = r as typeof instance),
        }),
    }),
  )
  return instance!
}

describe.each(['Select', 'MultiSelect'])('the registered %s', name => {
  it('takes the cursor into its search box when it opens', () => {
    expect(mounted(name).autoFilterFocus).toBe(true)
  })

  it('leaves the cursor on the trigger where a dropdown says so', () => {
    expect(mounted(name, { autoFilterFocus: false }).autoFilterFocus).toBe(false)
  })
})
