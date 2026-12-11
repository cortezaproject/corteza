import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Editor from './Editor.vue'

const ROUTE_ID = '526428651304910849'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: { routeID: ROUTE_ID }, name: 'system.apiGateway.edit' }),
  useRouter: () => ({ push: vi.fn(), resolve: () => ({ href: '' }) }),
}))

const empty = { template: '<div />' }
const mountEditor = (api, toast) =>
  mountWithContext(
    Editor,
    { systemAPI: api, additionalProvides: { $toast: toast } },
    {
      global: {
        stubs: {
          Teleport: true,
          MarkdownTextarea: empty,
          CEditorToolbar: empty,
          CFormItemList: empty,
          CFilterParamsEditor: empty,
          CDialog: empty,
        },
      },
    },
  )

const storedRoute = () => ({
  routeID: ROUTE_ID,
  endpoint: '/hooks/issue',
  method: 'POST',
  enabled: true,
  group: '0',
  meta: {
    description: 'Webhook: issues / issue.created',
    async: false,
    debug: true,
    labels: { 'human.connectionID': '111', 'human.webhookEvent': 'issue.created' },
  },
  canUpdateApigwRoute: true,
})

const storedFilters = () => [
  {
    filterID: '11',
    routeID: ROUTE_ID,
    ref: 'webhookAuth',
    kind: 'prefilter',
    weight: '0',
    enabled: true,
    params: {
      type: 'hmac',
      hmac: { secret: 's3cret', header: 'X-Hub-Signature-256', prefix: 'sha256=' },
    },
  },
  {
    filterID: '12',
    routeID: ROUTE_ID,
    ref: 'proxy',
    kind: 'processer',
    weight: '0',
    enabled: true,
    params: {
      location: 'https://example.com/hook',
      auth: { type: 'header', params: { 'X-Token': 'abc' } },
    },
  },
]

describe('API Gateway route editor save', () => {
  let api, toast

  beforeEach(() => {
    api = createMockSystemAPI()
    api.apigwRouteRead = vi.fn().mockResolvedValue(storedRoute())
    api.apigwRouteUpdate = vi.fn(async a => ({ ...storedRoute(), ...a }))
    api.apigwFilterDefFilter = vi.fn().mockResolvedValue([
      {
        name: 'webhookAuth',
        label: 'Webhook auth',
        kind: 'prefilter',
        params: [{ label: 'type', type: 'type', options: {} }],
      },
      {
        name: 'proxy',
        label: 'Proxy processer',
        kind: 'processer',
        params: [{ label: 'location', type: 'text', options: {} }],
      },
    ])
    api.apigwFilterList = vi.fn().mockResolvedValue({ set: storedFilters() })
    api.apigwFilterUpdate = vi.fn(async a => a)
    toast = {
      toastSuccess: vi.fn(),
      toastWarning: vi.fn(),
      toastErrorHandler: vi.fn(() => () => {}),
    }
  })

  it('opens clean', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    expect(w.vm.$.setupState.isDirty()).toBe(false)
  })

  it('keeps the meta the form does not show, labels included', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    s.route_.meta.description = 'Edited'
    await s.handleSubmit({ valid: true })
    await flushPromises()

    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
    expect(api.apigwRouteUpdate).toHaveBeenCalledWith(
      expect.objectContaining({
        routeID: ROUTE_ID,
        meta: {
          description: 'Edited',
          async: false,
          debug: true,
          labels: { 'human.connectionID': '111', 'human.webhookEvent': 'issue.created' },
        },
      }),
    )
    expect(s.isDirty()).toBe(false)
  })

  it('keeps the filter params the form does not show', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    for (const ref of ['webhookAuth', 'proxy']) {
      s.openFilterModal(s.filters.find(f => f.ref === ref))
      if (ref === 'proxy') s.modalFilter.params[0].value = 'https://example.com/other'
      s.onFilterModalSave()
    }
    await s.handleSubmit({ valid: true })
    await flushPromises()

    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
    const sent = Object.fromEntries(
      api.apigwFilterUpdate.mock.calls.map(([p]) => [p.filterID, p.params]),
    )
    expect(sent).toEqual({
      11: {
        type: 'hmac',
        hmac: { secret: 's3cret', header: 'X-Hub-Signature-256', prefix: 'sha256=' },
      },
      12: {
        location: 'https://example.com/other',
        auth: { type: 'header', params: { 'X-Token': 'abc' } },
      },
    })
  })
})
