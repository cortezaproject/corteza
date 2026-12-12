import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import Index from './Index.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRouter: () => ({ push: vi.fn() }),
}))

const ListStub = { props: ['sorting'], emits: ['sort'], template: '<div />' }

const mountIndex = api =>
  mountWithContext(
    Index,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
    {
      global: {
        stubs: {
          CResourceList: ListStub,
          CViewContainer: { template: '<div><slot /></div>' },
        },
      },
    },
  )

const list = w => w.findComponent(ListStub)

describe('Profiler', () => {
  let api

  beforeEach(() => {
    vi.useFakeTimers()
    api = createMockSystemAPI()
    api.apigwProfilerAggregation = vi.fn().mockResolvedValue({ set: [] })
  })

  afterEach(() => vi.useRealTimers())

  it('asks the server for the paths by count, most first', async () => {
    mountIndex(api)
    await flushPromises()

    expect(api.apigwProfilerAggregation).toHaveBeenCalledWith({ sort: 'count DESC' })
  })

  it('sorts by the column clicked, and flips the order on a second click', async () => {
    const w = mountIndex(api)
    await flushPromises()

    list(w).vm.$emit('sort', { sortField: 'time_avg', sortOrder: 1 })
    await flushPromises()
    expect(api.apigwProfilerAggregation).toHaveBeenLastCalledWith({ sort: 'time_avg ASC' })
    expect(list(w).props('sorting')).toEqual({ sortBy: 'time_avg', sortDesc: false })

    list(w).vm.$emit('sort', { sortField: 'time_avg', sortOrder: -1 })
    await flushPromises()
    expect(api.apigwProfilerAggregation).toHaveBeenLastCalledWith({ sort: 'time_avg DESC' })
  })
})
