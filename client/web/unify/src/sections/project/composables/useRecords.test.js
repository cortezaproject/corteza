import { describe, expect, it, vi } from 'vitest'

const api = {
  thingCreate: vi.fn(async body => ({ thingID: '9', ...body })),
  thingUpdate: vi.fn(async body => body),
}

vi.mock('vue', async importOriginal => ({
  ...(await importOriginal()),
  inject: () => api,
}))

const { useRecords } = await import('./useRecords')

const records = () =>
  useRecords(
    { projectID: '1' },
    {
      create: 'thingCreate',
      update: 'thingUpdate',
      idKey: 'thingID',
      fromApi: raw => ({ id: String(raw.thingID), name: raw.name }),
      toPayload: r => ({ name: r.name }),
    },
  )

describe('useRecords save stamp', () => {
  it('sends the version the record was read at, and none to overwrite or create', async () => {
    const r = records()

    await r.save({ id: '5', name: 'a', createdAt: 'c1', updatedAt: 'u1' })
    expect(api.thingUpdate).toHaveBeenLastCalledWith(expect.objectContaining({ updatedAt: 'u1' }))

    // Never updated: the creation time is the version.
    await r.save({ id: '5', name: 'a', createdAt: 'c1', updatedAt: null })
    expect(api.thingUpdate).toHaveBeenLastCalledWith(expect.objectContaining({ updatedAt: 'c1' }))

    await r.save({ id: '5', name: 'a', createdAt: 'c1', updatedAt: 'u1' }, { overwrite: true })
    expect(api.thingUpdate.mock.lastCall[0]).not.toHaveProperty('updatedAt')

    await r.save({ name: 'new', createdAt: null, updatedAt: null })
    expect(api.thingCreate.mock.lastCall[0]).not.toHaveProperty('updatedAt')
  })
})
