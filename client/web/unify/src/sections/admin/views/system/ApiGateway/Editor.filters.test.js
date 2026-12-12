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
const mountEditor = api =>
  mountWithContext(
    Editor,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastWarning: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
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

// The definitions as the server lists them with the profiler recording every request
const defs = () => [
  { name: 'queryParam', label: 'Query parameters', kind: 'prefilter', params: [] },
  { name: 'profiler', label: 'Profiler', kind: 'prefilter', hidden: true },
  {
    name: 'webhookAuth',
    label: 'Webhook auth',
    kind: 'prefilter',
    params: ['type', 'hmac', 'bearer', 'query'].map(label => ({
      label,
      type: label === 'type' ? 'type' : 'object',
      options: {},
    })),
  },
  { name: 'workflow', label: 'Workflow processer', kind: 'processer', params: [] },
  {
    name: 'eventDispatch',
    label: 'Event dispatch processer',
    kind: 'processer',
    hidden: true,
    params: [{ label: 'eventType', type: 'eventType', options: {} }],
  },
]

const storedFilters = () => [
  {
    filterID: '21',
    routeID: ROUTE_ID,
    ref: 'eventDispatch',
    kind: 'processer',
    weight: '0',
    enabled: true,
    params: { connectionID: '1', configuredConnectionID: '2', eventType: 'issue.created' },
  },
  {
    filterID: '22',
    routeID: ROUTE_ID,
    ref: 'profiler',
    kind: 'prefilter',
    weight: '0',
    enabled: true,
    params: {},
  },
]

describe('API Gateway route editor filters', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    api.apigwRouteRead = vi.fn().mockResolvedValue({
      routeID: ROUTE_ID,
      endpoint: '/hooks/issue',
      method: 'POST',
      enabled: true,
      meta: {},
      canUpdateApigwRoute: true,
    })
    api.apigwRouteUpdate = vi.fn(async a => ({ ...(await api.apigwRouteRead()), ...a }))
    api.apigwFilterDefFilter = vi.fn().mockResolvedValue(defs())
    api.apigwFilterList = vi.fn().mockResolvedValue({ set: storedFilters() })
    api.apigwFilterCreate = vi.fn(async a => a)
    api.apigwFilterUpdate = vi.fn(async a => a)
  })

  it('offers under Add only the filters that are not hidden', async () => {
    const w = mountEditor(api)
    await flushPromises()
    const s = w.vm.$.setupState

    expect(s.addFilterMenuItems.map(i => i.label)).toEqual(['Query parameters', 'Webhook auth'])

    s.activeStep = 'processer'
    await flushPromises()
    expect(s.addFilterMenuItems.map(i => i.label)).toEqual(['Workflow processer'])
  })

  it('shows the hidden filters a route already has', async () => {
    const w = mountEditor(api)
    await flushPromises()
    const s = w.vm.$.setupState

    expect(s.filtersForStep.map(f => f.label)).toEqual(['Profiler'])

    s.activeStep = 'processer'
    await flushPromises()
    const [dispatch] = s.filtersForStep
    expect(dispatch.label).toBe('Event dispatch processer')
    expect(dispatch.params).toEqual([
      { label: 'eventType', type: 'eventType', value: 'issue.created' },
    ])
  })

  it.each([
    ['hmac', { secret: 's3cret', header: 'X-Hub-Signature-256' }],
    ['bearer', { secret: 's3cret', header: 'Authorization' }],
    ['query', { secret: 's3cret', param: 'token' }],
    ['noop', null],
  ])('saves a new Webhook auth set to %s with the params it accepts', async (type, settings) => {
    const w = mountEditor(api)
    await flushPromises()
    const s = w.vm.$.setupState

    s.addFilterMenuItems.find(i => i.label === 'Webhook auth').command()
    const param = label => s.modalFilter.params.find(p => p.label === label)
    expect(param('type').value).toBe('hmac')

    // what was typed under another method first is not saved
    param('hmac').value.secret = 'typed first'
    param('type').value = type
    if (settings) Object.assign(param(type).value, settings)
    s.onFilterModalSave()

    await s.handleSubmit({ valid: true })
    await flushPromises()

    expect(api.apigwFilterCreate).toHaveBeenCalledTimes(1)
    const [sent] = api.apigwFilterCreate.mock.calls[0]
    expect(sent.ref).toBe('webhookAuth')
    expect(JSON.parse(JSON.stringify(sent.params))).toEqual(
      settings ? { type, [type]: settings } : { type },
    )
  })
})
