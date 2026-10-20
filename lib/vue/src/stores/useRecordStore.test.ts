import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createApp } from 'vue'
import { compose } from '@planetcrust/human-js'
import { useRecordStore } from './useRecordStore'
import { useModuleStore } from './useModuleStore'

// The stores read their API clients through inject, so they are created inside
// an app that provides a fake.
function storesWith(recordUpdate: ReturnType<typeof vi.fn>) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const app = createApp({})
  app.use(pinia)
  app.provide('$ComposeAPI', { recordUpdate })
  let out: {
    records: ReturnType<typeof useRecordStore>
    modules: ReturnType<typeof useModuleStore>
  }
  app.runWithContext(() => {
    out = { records: useRecordStore(), modules: useModuleStore() }
  })
  return out!
}

describe('useRecordStore.update', () => {
  const module = new compose.Module({
    moduleID: '2',
    namespaceID: '1',
    name: 'Thing',
    handle: 'thing',
    fields: [{ name: 'title', kind: 'String' }],
  })

  beforeEach(() => vi.restoreAllMocks())

  it('sends the optimistic-lock stamp only when the caller gives one', async () => {
    const recordUpdate = vi.fn().mockImplementation(async args => ({ ...args, values: [] }))
    const { records } = storesWith(recordUpdate)
    const record = new compose.Record(module, { recordID: '3', namespaceID: '1', moduleID: '2' })

    // What the store sends is the question; the response needs a cached
    // module this test does not build, so the rejection after it is expected.
    const send = (opts?: { updatedAt?: string }) => records.update(record, opts).catch(() => {})

    await send()
    expect(recordUpdate.mock.calls[0][0]).not.toHaveProperty('updatedAt')

    await send({ updatedAt: '2026-10-20T10:26:39.000Z' })
    expect(recordUpdate.mock.calls[1][0]).toMatchObject({
      recordID: '3',
      updatedAt: '2026-10-20T10:26:39.000Z',
    })

    await send({ updatedAt: undefined })
    expect(recordUpdate.mock.calls[2][0]).not.toHaveProperty('updatedAt')
  })
})
