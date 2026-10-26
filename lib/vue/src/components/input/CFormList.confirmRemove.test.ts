import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CFormList from './CFormList.vue'

const rows = [
  { id: 'a', saved: true },
  { id: 'b', saved: false },
]

const mountList = (confirmRemove: unknown) =>
  mount(CFormList, {
    props: { modelValue: rows, columns: [{ field: 'id' }], confirmRemove },
    global: {
      stubs: { CInputDelete: { name: 'CInputDelete', template: '<i class="confirm" />' } },
    },
  })

describe('CFormList confirmRemove', () => {
  it('asks on every row for a message', () => {
    expect(mountList('Sure?').findAll('.confirm').length).toBe(2)
  })

  it('asks only on the rows a function returns a message for', () => {
    const w = mountList((row: { saved: boolean }) => (row.saved ? 'Sure?' : ''))
    expect(w.findAll('.confirm').length).toBe(1)
    expect(w.findAll('button').filter(b => b.find('.pi-trash').exists()).length).toBe(1)
  })
})
