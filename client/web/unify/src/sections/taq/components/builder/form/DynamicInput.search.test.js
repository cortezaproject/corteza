import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// A Select with a long list of options (a Drive's folders) gets a search box.

vi.mock('./inputs/registry', () => ({
  resolveInputComponent: () => ({
    name: 'SelectStub',
    props: ['hideSearch', 'options'],
    template: '<div class="select" />',
  }),
}))

import DynamicInput from './DynamicInput.vue'

const optionsOf = n =>
  Array.from({ length: n }, (_, i) => ({ value: `f-${i}`, label: `Folder ${i}` }))

function hideSearch(props) {
  return mount(DynamicInput, {
    props: { argument: 'folderId', type: 'Select', ...props },
    global: {
      stubs: { CFormGroup: { template: '<div><slot /></div>' }, Button: true },
      mocks: { $t: k => k },
    },
  })
    .findComponent({ name: 'SelectStub' })
    .props('hideSearch')
}

describe('DynamicInput select search', () => {
  it('shows a search box on a list of eight options or more', () => {
    expect(hideSearch({ options: optionsOf(8) })).toBe(false)
  })

  it('leaves a short list without one', () => {
    expect(hideSearch({ options: optionsOf(7) })).toBe(true)
  })

  it('passes nothing to an input that is not a Select', () => {
    expect(hideSearch({ type: 'String', options: [] })).toBeUndefined()
  })
})
