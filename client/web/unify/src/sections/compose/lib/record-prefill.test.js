import { describe, it, expect } from 'vitest'
import { applyPrefillValues } from './record-prefill'

const module = {
  fields: [
    { name: 'title', isMulti: false },
    { name: 'tags', isMulti: true },
  ],
}

function record() {
  const values = {}
  return { values, setValue: (name, value) => (values[name] = value) }
}

describe('applyPrefillValues', () => {
  it("sets the module's fields, multi-value aware, and skips the rest", () => {
    const r = record()
    applyPrefillValues(r, module, { title: 'From workflow', tags: 'vip', unknown: 'x' })
    expect(r.values).toEqual({ title: 'From workflow', tags: ['vip'] })
  })

  it('takes the first entry of a list for a single-value field', () => {
    const r = record()
    applyPrefillValues(r, module, { title: ['a', 'b'] })
    expect(r.values).toEqual({ title: 'a' })
  })

  it('does nothing without values', () => {
    const r = record()
    applyPrefillValues(r, module, undefined)
    expect(r.values).toEqual({})
  })
})
