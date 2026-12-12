import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import Editor from './Editor.vue'

const ROUTE_ID = '526428651304910849'
const LOCALE = join(
  dirname(fileURLToPath(import.meta.url)),
  '../../../../../../../../../locale/en/human-webapp',
)

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

vi.mock('vue-router', async importOriginal => ({
  ...(await importOriginal()),
  useRoute: () => ({ params: { routeID: ROUTE_ID }, name: 'system.apiGateway.edit' }),
  useRouter: () => ({ push: vi.fn(), resolve: () => ({ href: '' }) }),
}))

// The en bundle, keyed the way the templates ask for it.
const messages = ['system', 'general'].reduce((acc, ns) => {
  const flatten = (node, path) => {
    if (node && typeof node === 'object') {
      for (const [k, v] of Object.entries(node)) flatten(v, [...path, k])
    } else {
      acc[path.join('.')] = node
    }
  }
  flatten(yaml.load(readFileSync(join(LOCALE, `${ns}.yaml`), 'utf8')), [ns])
  return acc
}, {})
const $t = (key, params = {}) =>
  String(messages[key] ?? key).replace(/\{(\w+)\}/g, (_, k) => params[k] ?? '')

const empty = { template: '<div />' }
const FormGroup = { template: '<div><slot /><slot name="description" /></div>' }
const Tab = { template: '<span role="tab"><slot /></span>' }
const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button type="button" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const mountEditor = (api, toast) =>
  mountWithContext(
    Editor,
    { systemAPI: api, additionalProvides: { $toast: toast } },
    {
      global: {
        mocks: { $t },
        stubs: {
          Teleport: true,
          MarkdownTextarea: empty,
          CEditorToolbar: empty,
          CFormItemList: empty,
          CFilterParamsEditor: empty,
          CDialog: empty,
          CFormGroup: FormGroup,
          Tab,
          Button,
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
  meta: { description: '', async: false },
  canUpdateApigwRoute: true,
})

const storedFilters = () => [
  {
    filterID: '11',
    routeID: ROUTE_ID,
    ref: 'header',
    kind: 'prefilter',
    weight: '0',
    enabled: true,
    params: { expr: 'true' },
  },
  {
    filterID: '13',
    routeID: ROUTE_ID,
    ref: 'redirection',
    kind: 'postfilter',
    weight: '0',
    enabled: true,
    params: { status: '302', location: 'https://example.com/done' },
  },
]

const tabLabels = w => w.findAll('[role="tab"]').map(t => t.text())

describe('API Gateway route editor: async and the endpoint address', () => {
  let api, toast, writeText

  beforeEach(() => {
    window.HumanAPI = 'http://localhost:1043/api'
    writeText = vi.fn().mockResolvedValue()
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })

    api = createMockSystemAPI()
    api.apigwRouteRead = vi.fn().mockResolvedValue(storedRoute())
    api.apigwRouteUpdate = vi.fn(async a => ({ ...storedRoute(), ...a }))
    api.apigwFilterDefFilter = vi.fn().mockResolvedValue([
      {
        name: 'header',
        label: 'Header',
        kind: 'prefilter',
        params: [{ label: 'expr', type: 'text', options: {} }],
      },
      {
        name: 'redirection',
        label: 'Redirection',
        kind: 'postfilter',
        params: [
          { label: 'status', type: 'status', options: {} },
          { label: 'location', type: 'text', options: {} },
        ],
      },
    ])
    api.apigwFilterList = vi.fn().mockResolvedValue({ set: storedFilters() })
    api.apigwFilterUpdate = vi.fn(async a => a)
    api.apigwFilterCreate = vi.fn(async a => a)
    api.apigwFilterDelete = vi.fn(async () => ({}))
    toast = {
      toastSuccess: vi.fn(),
      toastWarning: vi.fn(),
      toastErrorHandler: vi.fn(() => () => {}),
    }
  })

  afterEach(() => {
    delete window.HumanAPI
  })

  it('says in the route list that an async route answers 202 at once and runs no postfilters', () => {
    expect(messages['system.apigw.list.asyncHint']).toBe(
      'Answers 202 with an empty JSON object straight away and runs the request in the background. Postfilters do not run.',
    )
  })

  it('says on the Async switch that it answers 202 at once, and in its hint that postfilters do not run', () => {
    expect(messages['system.apigw.editor.info.asyncDescription']).toBe(
      'Answers 202 straight away and runs the request in the background.',
    )
    expect(messages['system.apigw.editor.info.asyncHint']).toBe(
      'Postfilters do not run on an async route, and the caller always gets 202 with an empty JSON object.',
    )
  })

  it('hides the Postfiltering tab while Async is on, before saving too', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    expect(tabLabels(w)).toEqual(['Prefiltering', 'Processing', 'Postfiltering'])

    s.route_.meta.async = true
    await nextTick()
    expect(tabLabels(w)).toEqual(['Prefiltering', 'Processing'])

    s.route_.meta.async = false
    await nextTick()
    expect(tabLabels(w)).toEqual(['Prefiltering', 'Processing', 'Postfiltering'])
  })

  it('opens Prefiltering when Postfiltering was the open tab', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    s.activeStep = 'postfilter'
    await nextTick()
    s.route_.meta.async = true
    await nextTick()

    expect(s.activeStep).toBe('prefilter')
  })

  it('keeps the saved postfilters when the route is saved with Async on', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    s.route_.meta.async = true
    s.openFilterModal(s.filters.find(f => f.ref === 'header'))
    s.modalFilter.params[0].value = 'false'
    s.onFilterModalSave()
    await s.handleSubmit({ valid: true })
    await flushPromises()

    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
    expect(api.apigwRouteUpdate).toHaveBeenCalledWith(
      expect.objectContaining({ meta: expect.objectContaining({ async: true }) }),
    )
    expect(api.apigwFilterUpdate.mock.calls.map(([p]) => p.filterID)).toEqual(['11'])
    expect(api.apigwFilterCreate).not.toHaveBeenCalled()
    expect(api.apigwFilterDelete).not.toHaveBeenCalled()

    s.route_.meta.async = false
    await nextTick()
    s.activeStep = 'postfilter'
    await nextTick()
    expect(s.filtersForStep.map(f => f.filterID)).toEqual(['13'])
  })

  it('shows the address the route is called at, with Copy', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    const line = w.find('[data-test-id="endpoint-address"]')
    expect(line.text()).toContain('Called at http://localhost:1043/api/gateway/hooks/issue')

    await w.find('[data-test-id="endpoint-address-copy"]').trigger('click')
    await flushPromises()
    expect(writeText).toHaveBeenCalledWith('http://localhost:1043/api/gateway/hooks/issue')
    expect(toast.toastSuccess).toHaveBeenCalled()
  })

  it('shows the gateway address and no Copy while the endpoint is empty', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()
    const s = w.vm.$.setupState

    s.route_.endpoint = ''
    await nextTick()

    const line = w.find('[data-test-id="endpoint-address"]')
    expect(line.text()).toContain('Called at http://localhost:1043/api/gateway/…')
    expect(w.find('[data-test-id="endpoint-address-copy"]').exists()).toBe(false)
  })

  it('suggests an endpoint shaped like a gateway path', async () => {
    const w = mountEditor(api, toast)
    await flushPromises()

    expect(w.find('#endpoint').attributes('placeholder')).toBe('/orders/{id}')
  })
})
