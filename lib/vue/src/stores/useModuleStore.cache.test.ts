import { afterEach, describe, expect, it, vi } from 'vitest'
import { createTestPinia } from '@planetcrust/human-test-utils'
import { useModuleStore } from './useModuleStore'

// The picker's module cache: a namespace read once answers from the cache,
// an empty one included, is read again in the background once it is a minute
// old, and lookups by ID answer from an index across namespaces.

const mod = (moduleID: string, namespaceID: string, name = `Module ${moduleID}`) => ({
  moduleID,
  namespaceID,
  handle: `m${moduleID}`,
  name,
  fields: [],
})

function setup(moduleList: ReturnType<typeof vi.fn>) {
  createTestPinia({ $ComposeAPI: { moduleList, moduleRead: vi.fn() } })
  return useModuleStore()
}

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('useModuleStore loadFor', () => {
  it('reads a namespace with no modules once', async () => {
    const moduleList = vi.fn().mockResolvedValue({ set: [] })
    const store = setup(moduleList)

    expect(await store.loadFor('1')).toEqual([])
    expect(await store.loadFor('1')).toEqual([])
    await store.loadFor('1')

    expect(moduleList).toHaveBeenCalledTimes(1)
  })

  it('shares one read between pickers opening together', async () => {
    const moduleList = vi.fn().mockResolvedValue({ set: [mod('10', '1')] })
    const store = setup(moduleList)

    const [a, b] = await Promise.all([store.loadFor('1'), store.loadFor('1')])

    expect(moduleList).toHaveBeenCalledTimes(1)
    expect(a.map((m: any) => m.moduleID)).toEqual(['10'])
    expect(b.map((m: any) => m.moduleID)).toEqual(['10'])
  })

  it('reads a cached namespace again in the background once a minute old', async () => {
    vi.useFakeTimers()
    const moduleList = vi.fn().mockResolvedValueOnce({ set: [mod('10', '1', 'Old')] })
    const store = setup(moduleList)
    await store.loadFor('1')

    vi.advanceTimersByTime(30_000)
    await store.loadFor('1')
    expect(moduleList).toHaveBeenCalledTimes(1)

    moduleList.mockResolvedValueOnce({ set: [mod('10', '1', 'Renamed'), mod('11', '1')] })
    vi.advanceTimersByTime(31_000)
    const answered = await store.loadFor('1')
    expect(answered.map((m: any) => m.name)).toEqual(['Old'])
    expect(moduleList).toHaveBeenCalledTimes(2)

    await vi.waitFor(() => expect(store.modulesFor('1')).toHaveLength(2))
    expect(store.getByID('10')?.name).toBe('Renamed')
    expect(store.getByID('11')).toBeDefined()

    await store.loadFor('1')
    expect(moduleList).toHaveBeenCalledTimes(2)
  })

  it('reads the full list for a namespace holding only one module found by ID', async () => {
    const moduleList = vi.fn().mockResolvedValue({ set: [mod('10', '1'), mod('11', '1')] })
    const store = setup(moduleList)
    store.updateSet([mod('10', '1')])

    const list = await store.loadFor('1')

    expect(moduleList).toHaveBeenCalledTimes(1)
    expect(list).toHaveLength(2)
  })
})

describe('useModuleStore getByID', () => {
  it('answers across namespaces without scanning', async () => {
    const moduleList = vi.fn(({ namespaceID }: { namespaceID: string }) =>
      Promise.resolve({
        set: Array.from({ length: 100 }, (_, i) => mod(`${namespaceID}${i}`, namespaceID)),
      }),
    )
    const store = setup(moduleList)
    await store.loadFor('7')
    await store.loadFor('8')

    expect(store.getByID('750')?.namespaceID).toBe('7')
    expect(store.getByID('899')?.namespaceID).toBe('8')
    expect(store.getByID('nope')).toBeUndefined()

    const find = vi.spyOn(Array.prototype, 'find')
    for (let i = 0; i < 50; i++) store.getByID(`8${i}`)
    expect(find).not.toHaveBeenCalled()
  })
})
