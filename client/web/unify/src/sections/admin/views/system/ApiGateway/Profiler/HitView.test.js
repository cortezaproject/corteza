import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Hit from './Hit.vue'

const push = vi.fn()
vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: { hitID: 'abc' } }),
  useRouter: () => ({ push }),
}))

const apiHit = extra => ({
  ID: 'abc',
  http_status_code: '200',
  time_start: '2026-11-04T15:44:16+01:00',
  time_duration: 0.005,
  route: '42',
  body: btoa('{"orderID":"A-1001"}'),
  request: {
    Method: 'POST',
    URL: { Path: '/orders' },
    RequestURI: '/api/gateway/orders',
    Header: { 'X-Order-Source': ['webshop'] },
  },
  ...extra,
})

const mountHit = api =>
  mountWithContext(
    Hit,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
    {
      global: {
        mocks: { $router: { push, go: vi.fn() } },
        stubs: {
          CViewContainer: { template: '<div><slot /></div>' },
          Button: {
            props: ['to'],
            template: '<button :data-to="to && JSON.stringify(to)"><slot /></button>',
          },
          CCodeEditor: {
            props: ['modelValue', 'language'],
            template: '<pre data-code :data-lang="language">{{ modelValue }}</pre>',
          },
        },
      },
    },
  )

const section = (w, id) => w.find(`[data-testid="profiler-hit-${id}"]`)

describe('Profiler hit', () => {
  let api

  beforeEach(() => {
    push.mockReset()
    api = createMockSystemAPI()
    api.baseURL = 'http://localhost:1743/api/system'
  })

  it('shows the request, its headers and its body', async () => {
    api.apigwProfilerHit = vi.fn().mockResolvedValue(apiHit())
    const w = mountHit(api)
    await flushPromises()

    expect(section(w, 'request').text()).toContain('/api/gateway/orders')
    expect(section(w, 'request').text()).toContain('POST')
    expect(section(w, 'headers').text()).toContain('X-Order-Source')
    expect(section(w, 'headers').text()).toContain('webshop')
    const code = section(w, 'body').find('[data-code]')
    expect(code.attributes('data-lang')).toBe('json')
    expect(code.text()).toContain('"orderID": "A-1001"')
  })

  it('opens the route the hit was recorded on', async () => {
    api.apigwProfilerHit = vi.fn().mockResolvedValue(apiHit())
    const w = mountHit(api)
    await flushPromises()

    const link = w.find('[data-testid="profiler-hit-route"]')
    expect(link.attributes('as')).toBe('router-link')
    expect(link.attributes('target')).toBe('_blank')
    expect(JSON.parse(link.attributes('data-to'))).toEqual({
      name: 'system.apiGateway.edit',
      params: { routeID: '42' },
    })
  })

  it('offers no route for a hit recorded outside any route, and no code view without a body', async () => {
    api.apigwProfilerHit = vi.fn().mockResolvedValue(apiHit({ route: '0', body: null }))
    const w = mountHit(api)
    await flushPromises()

    expect(w.find('[data-testid="profiler-hit-route"]').exists()).toBe(false)
    expect(section(w, 'body').find('[data-code]').exists()).toBe(false)
  })

  it('copies the request as a cURL command against the API origin', async () => {
    const writeText = vi.fn().mockResolvedValue()
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    api.apigwProfilerHit = vi.fn().mockResolvedValue(apiHit())
    const w = mountHit(api)
    await flushPromises()

    await w.find('[data-testid="profiler-hit-curl"]').trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText.mock.calls[0][0]).toMatch(
      /^curl -X POST 'http:\/\/localhost:1743\/api\/gateway\/orders'/,
    )
    vi.unstubAllGlobals()
  })
})
