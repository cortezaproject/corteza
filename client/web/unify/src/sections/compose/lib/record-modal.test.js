import { describe, it, expect } from 'vitest'
import { reactive } from 'vue'
import { hasRecordModal, usePageEditFlag } from './record-modal'

const modalQuery = (extra = {}) => ({ recordPageID: 'P2', recordID: 'R2', ...extra })

describe('hasRecordModal', () => {
  it('needs both the record page and the record', () => {
    expect(hasRecordModal(modalQuery())).toBe(true)
    expect(hasRecordModal({ recordID: 'R2' })).toBe(false)
    expect(hasRecordModal({ recordPageID: 'P2' })).toBe(false)
    expect(hasRecordModal({})).toBe(false)
  })
})

describe('usePageEditFlag', () => {
  it('follows ?edit while no modal is open', () => {
    const route = reactive({ query: {} })
    const pageEdit = usePageEditFlag(route)
    expect(pageEdit.value).toBe(false)

    route.query = { edit: '1' }
    expect(pageEdit.value).toBe(true)

    route.query = {}
    expect(pageEdit.value).toBe(false)
  })

  it('keeps the page in view when a modal opens in edit mode', () => {
    const route = reactive({ query: {} })
    const pageEdit = usePageEditFlag(route)

    route.query = modalQuery({ edit: '1' })
    expect(pageEdit.value).toBe(false)
  })

  it('keeps the page in edit while a modal is open and after its edit flag goes', () => {
    const route = reactive({ query: { edit: '1' } })
    const pageEdit = usePageEditFlag(route)

    route.query = modalQuery({ edit: '1' })
    expect(pageEdit.value).toBe(true)

    route.query = modalQuery()
    expect(pageEdit.value).toBe(true)
  })

  it('ignores ?edit on a deep link that opens a modal', () => {
    const route = reactive({ query: modalQuery({ edit: '1' }) })
    expect(usePageEditFlag(route).value).toBe(false)
  })
})
