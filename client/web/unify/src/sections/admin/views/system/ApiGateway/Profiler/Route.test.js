import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Route from './Route.vue'

// The confirm dialog, answered by the test through the options it was given.
const confirm = vi.hoisted(() => ({ require: vi.fn() }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => confirm }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: { routeID: btoa('/orders') } }),
  useRouter: () => ({ push: vi.fn() }),
}))

const hit = (id, route) => ({ hitID: id, route })

const mountRoute = api =>
  mountWithContext(
    Route,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
    {
      global: {
        stubs: {
          CResourceList: { template: '<div><slot name="header" /></div>' },
          CViewContainer: { template: '<div><slot /></div>' },
        },
      },
    },
  )

const purgeButton = w => w.find('[data-testid="profiler-purge-route"]')

describe('Profiler route', () => {
  let api

  beforeEach(() => {
    confirm.require.mockReset()
    api = createMockSystemAPI()
    api.apigwProfilerRoute = vi.fn().mockResolvedValue({ set: [hit('1', '42'), hit('2', '42')] })
    api.apigwProfilerPurge = vi.fn().mockResolvedValue({})
  })

  it('purges the route its hits were recorded on, once confirmed, and reloads', async () => {
    const w = mountRoute(api)
    await flushPromises()

    await purgeButton(w).trigger('click')
    expect(confirm.require).toHaveBeenCalledTimes(1)
    expect(api.apigwProfilerPurge).not.toHaveBeenCalled()

    api.apigwProfilerRoute.mockResolvedValue({ set: [] })
    await confirm.require.mock.calls[0][0].accept()
    await flushPromises()

    expect(api.apigwProfilerPurge).toHaveBeenCalledTimes(1)
    expect(api.apigwProfilerPurge).toHaveBeenCalledWith({ routeID: '42' })
    expect(api.apigwProfilerRoute).toHaveBeenCalledTimes(2)
    expect(purgeButton(w).exists()).toBe(false)
  })

  it('offers no purge for hits recorded outside any route', async () => {
    api.apigwProfilerRoute.mockResolvedValue({ set: [hit('1', '0'), hit('2', undefined)] })
    const w = mountRoute(api)
    await flushPromises()

    expect(purgeButton(w).exists()).toBe(false)
  })
})
