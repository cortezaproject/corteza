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

const hit = (id, route) => ({ ID: id, route })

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
          CResourceList: {
            props: ['items'],
            template:
              '<div><slot name="header" /><i v-for="i in items" class="hit">{{ i.hitID }}</i><slot name="footer" /></div>',
          },
          CViewContainer: { template: '<div><slot /></div>' },
        },
      },
    },
  )

const purgeButton = w => w.find('[data-testid="profiler-purge-route"]')
const loadOlderButton = w => w.find('[data-testid="profiler-load-older"]')
const shownHits = w => w.findAll('.hit').map(h => h.text())

describe('Profiler route', () => {
  let api

  beforeEach(() => {
    confirm.require.mockReset()
    api = createMockSystemAPI()
    api.apigwProfilerRoute = vi.fn().mockResolvedValue({ set: [hit('1', '42'), hit('2', '42')] })
    api.apigwProfilerPurgePath = vi.fn().mockResolvedValue({})
  })

  it('purges the requests on its path, once confirmed, and reloads', async () => {
    const w = mountRoute(api)
    await flushPromises()

    await purgeButton(w).trigger('click')
    expect(confirm.require).toHaveBeenCalledTimes(1)
    expect(api.apigwProfilerPurgePath).not.toHaveBeenCalled()

    api.apigwProfilerRoute.mockResolvedValue({ set: [] })
    await confirm.require.mock.calls[0][0].accept()
    await flushPromises()

    expect(api.apigwProfilerPurgePath).toHaveBeenCalledTimes(1)
    expect(api.apigwProfilerPurgePath).toHaveBeenCalledWith({ path: '/orders' })
    expect(api.apigwProfilerRoute).toHaveBeenCalledTimes(2)
    expect(purgeButton(w).exists()).toBe(false)
  })

  it('offers the purge for requests recorded outside any route', async () => {
    api.apigwProfilerRoute.mockResolvedValue({ set: [hit('1', '0'), hit('2', undefined)] })
    const w = mountRoute(api)
    await flushPromises()

    expect(purgeButton(w).exists()).toBe(true)
  })

  it('lists newest first and loads older pages through the server cursor', async () => {
    api.apigwProfilerRoute
      .mockResolvedValueOnce({ set: [hit('5'), hit('4')], filter: { next: '3' } })
      .mockResolvedValueOnce({ set: [hit('3'), hit('2')], filter: { next: '1' } })
      .mockResolvedValueOnce({ set: [hit('1')], filter: {} })
    const w = mountRoute(api)
    await flushPromises()

    expect(api.apigwProfilerRoute).toHaveBeenLastCalledWith(
      expect.objectContaining({ sort: 'time_start DESC', before: undefined }),
    )

    await loadOlderButton(w).trigger('click')
    await flushPromises()
    expect(api.apigwProfilerRoute).toHaveBeenLastCalledWith(
      expect.objectContaining({ sort: 'time_start DESC', before: '3' }),
    )

    await loadOlderButton(w).trigger('click')
    await flushPromises()
    expect(api.apigwProfilerRoute).toHaveBeenLastCalledWith(
      expect.objectContaining({ before: '1' }),
    )

    expect(shownHits(w)).toEqual(['5', '4', '3', '2', '1'])
    expect(loadOlderButton(w).exists()).toBe(false)
  })
})
