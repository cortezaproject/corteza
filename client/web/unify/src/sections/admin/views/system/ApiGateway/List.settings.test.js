import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { PermissionsKey, PrimeVueComponentsPlugin } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import List from './List.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: {}, query: {}, name: 'system.apiGateway' }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), resolve: () => ({ href: '' }) }),
}))

const HINT = 'system.apigw.settings.profiler.globalHint'

const mountList = api =>
  mountWithContext(
    List,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} },
        [PermissionsKey]: { open: vi.fn() },
      },
    },
    {
      global: {
        plugins: [[PrimeVue, { unstyled: true }], PrimeVueComponentsPlugin],
        directives: { tooltip: {} },
        stubs: {
          Teleport: true,
          CResourceList: { template: '<div />' },
          CViewContainer: { template: '<div><slot /></div>' },
        },
      },
    },
  )

const settings = (enabled, global) => [
  { name: 'apigw.profiler.enabled', value: enabled },
  { name: 'apigw.profiler.global', value: global },
]

describe('API Gateway settings card', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    api.apigwRouteListCancellable = vi.fn(() => ({
      response: () => Promise.resolve({ set: [], filter: {} }),
      cancel: vi.fn(),
    }))
  })

  it('says what Every request records only while it is picked', async () => {
    api.settingsList = vi.fn().mockResolvedValue(settings(true, true))
    const w = mountList(api)
    await flushPromises()

    expect(w.text()).toContain(HINT)

    await w.find('[data-test-id="apigw-profiler-filter"]').trigger('click')
    expect(w.text()).not.toContain(HINT)

    await w.find('[data-test-id="apigw-profiler-disabled"]').trigger('click')
    expect(w.text()).not.toContain(HINT)

    await w.find('[data-test-id="apigw-profiler-global"]').trigger('click')
    expect(w.text()).toContain(HINT)
  })

  it('shows no hint when the profiler records only routes with the filter', async () => {
    api.settingsList = vi.fn().mockResolvedValue(settings(true, false))
    const w = mountList(api)
    await flushPromises()

    expect(w.find('[data-test-id="apigw-profiler-filter"]').attributes('aria-checked')).toBe('true')
    expect(w.text()).not.toContain(HINT)
  })
})
