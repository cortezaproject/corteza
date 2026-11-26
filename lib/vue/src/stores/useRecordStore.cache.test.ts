import { describe, expect, it, vi } from 'vitest'
import { createTestPinia } from '@planetcrust/human-test-utils'
import { compose } from '@planetcrust/human-js'
import { useModuleStore } from './useModuleStore'
import { useRecordStore } from './useRecordStore'

// The record cache keeps at most 5,000 records, dropping the least recently
// stored or read first, and `loading` holds while any record list runs.

const MODULE = {
  moduleID: '5',
  namespaceID: '1',
  handle: 'lead',
  name: 'Lead',
  fields: [{ name: 'title', kind: 'String' }],
}
const raw = (id: number) => ({ recordID: String(id), moduleID: '5', namespaceID: '1', values: [] })

function setup(recordList: (...a: any[]) => Promise<any>) {
  createTestPinia({ $ComposeAPI: { recordList: vi.fn(recordList), recordRead: vi.fn() } })
  useModuleStore().updateSet([new compose.Module(MODULE)])
  return useRecordStore()
}

function deferred<T>() {
  let resolve!: (v: T) => void
  const promise = new Promise<T>(r => (resolve = r))
  return { promise, resolve }
}

describe('useRecordStore cache', () => {
  it('keeps the 5,000 most recent records', async () => {
    const store = setup(async ({ limit, pageCursor }) => {
      const from = Number(pageCursor || 0)
      return { set: Array.from({ length: limit }, (_, i) => raw(from + i + 1)) }
    })

    await store.list({ namespaceID: '1', moduleID: '5', limit: 3000 })
    await store.list({ namespaceID: '1', moduleID: '5', limit: 3000, pageCursor: '3000' })

    expect(store.getByID('1000')).toBeNull()
    expect(store.getByID('1001')).not.toBeNull()
    expect(store.getByID('6000')).not.toBeNull()
  })

  it('keeps a record it has just read from the cache', async () => {
    const store = setup(async ({ limit, pageCursor }) => {
      const from = Number(pageCursor || 0)
      return { set: Array.from({ length: limit }, (_, i) => raw(from + i + 1)) }
    })

    await store.list({ namespaceID: '1', moduleID: '5', limit: 5000 })
    await store.findByID({ namespaceID: '1', moduleID: '5', recordID: '1' })
    await store.list({ namespaceID: '1', moduleID: '5', limit: 1, pageCursor: '5000' })

    expect(store.getByID('1')).not.toBeNull()
    expect(store.getByID('2')).toBeNull()
  })

  it('stays loading until the last of two lists has answered', async () => {
    const answers: Array<ReturnType<typeof deferred<any>>> = []
    const store = setup(() => {
      const d = deferred<any>()
      answers.push(d)
      return d.promise
    })

    const a = store.list({ namespaceID: '1', moduleID: '5' })
    const b = store.list({ namespaceID: '1', moduleID: '5' })
    expect(store.loading).toBe(true)

    answers[0].resolve({ set: [raw(1)] })
    await a
    expect(store.loading).toBe(true)

    answers[1].resolve({ set: [raw(2)] })
    await b
    expect(store.loading).toBe(false)
  })

  it('empties everything on clearAll', async () => {
    const store = setup(async () => ({ set: [raw(1)] }))
    await store.list({ namespaceID: '1', moduleID: '5' })

    store.clearAll()

    expect(store.getByID('1')).toBeNull()
    expect(store.loading).toBe(false)
  })
})
