import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const t = (k, p = {}) =>
  `${k}${typeof p === 'object' && Object.keys(p).length ? ' ' + JSON.stringify(p) : ''}`
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t, te: () => true }) }))

import ExportDialog from './ExportDialog.vue'

const Button = {
  props: ['label', 'disabled'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const CDialog = {
  props: ['visible', 'title'],
  emits: ['update:visible'],
  template:
    '<div v-if="visible" v-bind="$attrs"><h2 data-part="title">{{ title }}</h2><slot /><footer><slot name="footer" /></footer></div>',
}
const CInputChoices = {
  props: ['modelValue', 'options', 'label'],
  emits: ['update:modelValue'],
  template:
    '<div v-bind="$attrs"><button v-for="o in options" :key="o.value" :data-choice="o.value" @click="$emit(\'update:modelValue\', o.value)">{{ o.label }}</button></div>',
}
const CCheckbox = {
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" v-bind="$attrs" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}
const CTypeChip = {
  props: ['label', 'resource', 'hue'],
  template: '<span v-bind="$attrs" :data-resource="resource" :data-hue="hue">{{ label }}</span>',
}
const slotted = { template: '<div v-bind="$attrs"><slot /></div>' }

const item = (kind, handle, name) => ({ kind, handle, name })
const lead = item('module', 'crm/lead', 'Lead')
const deal = item('module', 'crm/deal', 'Deal')
const ns = item('namespace', 'crm', 'CRM')
const chart = item('chart', 'crm/pipeline', 'Pipeline')

let api

const mountDialog = (props = {}) =>
  mount(ExportDialog, {
    props: { visible: false, kind: 'module', select: ['module:crm/lead'], name: 'Lead', ...props },
    global: {
      provide: { $ComposeAPI: api },
      components: { Button },
      stubs: { CDialog, CInputChoices, CCheckbox, CTypeChip, CNotice: slotted },
    },
  })

const open = async w => {
  await w.setProps({ visible: true })
  await flushPromises()
}

const holdRow = (w, handle) => w.get(`[data-part="hold"][data-handle="${handle}"]`)

describe('ExportDialog', () => {
  beforeEach(() => {
    api = {
      baseURL: 'http://api',
      accessTokenFn: () => 'tok',
      namespaceExportBundleEndpoint: () => '/namespace/export/bundle.zip',
      namespaceExportPlan: vi.fn().mockResolvedValue({
        holds: [deal, lead, ns],
        requires: [item('role', 'sales', 'Sales')],
        usedBy: [chart],
      }),
    }
  })

  afterEach(() => vi.restoreAllMocks())

  it('asks what the chosen resource takes with it and lists it', async () => {
    const w = mountDialog()
    await open(w)

    expect(api.namespaceExportPlan).toHaveBeenCalledWith({
      select: ['module:crm/lead'],
      depth: 'related',
      without: [],
    })
    expect(w.get('[data-part="title"]').text()).toContain('"name":"Lead"')
    expect(w.findAll('[data-part="hold"]').map(r => r.attributes('data-handle'))).toEqual([
      'crm',
      'crm/deal',
      'crm/lead',
    ])
    expect(w.get('[data-test-id="export-holds"]').text()).toContain('{"n":3,"m":3}')

    // each kind in its own glyph and hue
    expect(holdRow(w, 'crm').get('[data-part="kind"]').attributes('data-resource')).toBe(
      'compose:namespace',
    )
    expect(w.get('[data-test-id="export-requires"]').text()).toContain('Sales')
    expect(w.get('[data-test-id="export-used-by"]').text()).toContain('Pipeline')
    expect(w.get('[data-test-id="export-submit"]').text()).toContain('"count":3')
  })

  it('offers each kind its own depths, a namespace one without what it holds', async () => {
    const w = mountDialog()
    await open(w)
    const depths = () => w.findAll('[data-test-id="export-depth"] [data-choice]')
    expect(depths().map(b => b.attributes('data-choice'))).toEqual([
      'alone',
      'related',
      'everything',
    ])

    const offered = {
      namespace: ['bare', 'alone', 'related'],
      workflow: ['alone', 'related'],
      taq: ['alone', 'related'],
      application: ['alone', 'related'],
      template: ['alone', 'related'],
    }
    for (const [kind, depths] of Object.entries(offered)) {
      const other = mountDialog({ kind, select: [`${kind}:x`] })
      await open(other)
      expect(
        other
          .findAll('[data-test-id="export-depth"] [data-choice]')
          .map(b => b.attributes('data-choice')),
      ).toEqual(depths)
    }
  })

  it('words the depths of a TAQ, an application and a template for that kind', async () => {
    for (const kind of ['taq', 'application', 'template']) {
      const w = mountDialog({ kind, select: [`${kind}:x`] })
      await open(w)
      const labels = w.findAll('[data-test-id="export-depth"] [data-choice]').map(b => b.text())
      expect(labels).toEqual([
        `general.transfer.export.depth.alone.${kind}.label`,
        `general.transfer.export.depth.related.${kind}.label`,
      ])
      expect(api.namespaceExportPlan).toHaveBeenLastCalledWith(
        expect.objectContaining({ select: [`${kind}:x`], depth: 'related' }),
      )
    }
  })

  it('offers a role no choice and says in one line what is exported', async () => {
    const w = mountDialog({ kind: 'role', select: ['role:sales'] })
    await open(w)
    expect(w.find('[data-test-id="export-depth"]').exists()).toBe(false)
    expect(w.get('[data-test-id="export-only"]').text()).toBe('general.transfer.export.only.role')
    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith({
      select: ['role:sales'],
      depth: 'related',
      without: [],
    })
  })

  it('says what stays behind for a workflow, a TAQ and an application, and for nothing else', async () => {
    for (const kind of ['workflow', 'taq', 'application']) {
      const w = mountDialog({ kind, select: [`${kind}:x`] })
      await open(w)
      expect(w.get('[data-test-id="export-secrets"]').text()).toBe(
        `general.transfer.export.secrets.${kind}`,
      )
    }
    for (const kind of ['role', 'template', 'module']) {
      const w = mountDialog({ kind, select: [`${kind}:x`] })
      await open(w)
      expect(w.find('[data-test-id="export-secrets"]').exists(), kind).toBe(false)
    }
  })

  it('lists what a TAQ needs and the IDs it could not write by name', async () => {
    api.namespaceExportPlan.mockResolvedValue({
      holds: [item('taq', 'on_deal', 'On deal')],
      requires: [
        item('agent', 'helper'),
        item('configured-connection', 'Mail'),
        item('connection', 'gmail'),
        item('user', 'runner@example.com'),
      ],
      usedBy: [],
      unportable: [
        { kind: 'module', handle: '42', name: 'taq on_deal, step "find" argument module' },
      ],
    })
    const w = mountDialog({ kind: 'taq', select: ['taq:on_deal'] })
    await open(w)

    const requires = w.findAll('[data-part="require"]')
    expect(requires.map(r => r.get('[data-part="kind"]').attributes('data-resource'))).toEqual([
      'system:user',
      'system:connection',
      'system:configured-connection',
      'system:agent',
    ])
    const notice = w.get('[data-test-id="export-unportable"]')
    expect(notice.text()).toContain('{"count":1}')
    expect(notice.get('[data-part="unportable"]').text()).toContain('"id":"42"')
    expect(notice.get('[data-part="unportable"]').text()).toContain('step \\"find\\"')
  })

  it('shows no unportable notice when every ID was written by name', async () => {
    const w = mountDialog()
    await open(w)
    expect(w.find('[data-test-id="export-unportable"]').exists()).toBe(false)
  })

  it('says it holds what was last saved only when the editor has unsaved changes', async () => {
    const dirty = mountDialog({ kind: 'taq', select: ['taq:x'], unsaved: true })
    await open(dirty)
    expect(dirty.get('[data-test-id="export-unsaved"]').text()).toBe(
      'general.transfer.export.unsaved',
    )

    const clean = mountDialog({ kind: 'taq', select: ['taq:x'] })
    await open(clean)
    expect(clean.find('[data-test-id="export-unsaved"]').exists()).toBe(false)
  })

  it('asks again when the depth changes', async () => {
    const w = mountDialog()
    await open(w)
    await w.get('[data-test-id="export-depth"] [data-choice="alone"]').trigger('click')
    await flushPromises()

    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith(
      expect.objectContaining({ depth: 'alone' }),
    )
  })

  it('keeps the chosen resource ticked for good', async () => {
    const w = mountDialog()
    await open(w)
    expect(holdRow(w, 'crm/lead').get('input').attributes('disabled')).toBeDefined()
    expect(holdRow(w, 'crm/deal').get('input').attributes('disabled')).toBeUndefined()
  })

  it('leaves out what is unticked, keeps it listed, and takes it back when ticked', async () => {
    const w = mountDialog()
    await open(w)

    api.namespaceExportPlan.mockResolvedValue({
      holds: [lead, ns],
      requires: [deal],
      usedBy: [chart],
    })
    await holdRow(w, 'crm/deal').get('input').setValue(false)
    await flushPromises()

    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith({
      select: ['module:crm/lead'],
      depth: 'related',
      without: ['module:crm/deal'],
    })
    const dropped = holdRow(w, 'crm/deal')
    expect(dropped.attributes('data-included')).toBe('false')
    expect(dropped.get('[data-part="note"]').text()).toBe('general.transfer.export.leftOut')
    expect(w.get('[data-test-id="export-holds"]').text()).toContain('{"n":2,"m":3}')

    await dropped.get('input').setValue(true)
    await flushPromises()
    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith(
      expect.objectContaining({ without: [] }),
    )
  })

  it('adds what also uses the chosen resource to the selection', async () => {
    const w = mountDialog()
    await open(w)
    await w.get('[data-part="used-by"] [data-part="add"]').trigger('click')
    await flushPromises()

    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith({
      select: ['module:crm/lead', 'chart:crm/pipeline'],
      depth: 'related',
      without: [],
    })
  })

  it('shows a refused plan as a notice and offers no export', async () => {
    api.namespaceExportPlan.mockRejectedValue(new Error('not allowed to export namespace crm'))
    const w = mountDialog()
    await open(w)

    expect(w.get('[data-test-id="export-error"]').text()).toBe(
      'not allowed to export namespace crm',
    )
    expect(w.get('[data-test-id="export-submit"]').attributes('disabled')).toBeDefined()
  })

  it('downloads the bundle for the choices made and closes', async () => {
    const opened = vi.spyOn(window, 'open').mockImplementation(() => null)
    const w = mountDialog()
    await open(w)
    await holdRow(w, 'crm/deal').get('input').setValue(false)
    await flushPromises()
    await w.get('[data-test-id="export-submit"]').trigger('click')

    const url = new URL(opened.mock.calls[0][0])
    expect(url.origin + url.pathname).toBe('http://api/namespace/export/bundle.zip')
    expect(url.searchParams.getAll('select')).toEqual(['module:crm/lead'])
    expect(url.searchParams.get('depth')).toBe('related')
    expect(url.searchParams.getAll('without')).toEqual(['module:crm/deal'])
    expect(url.searchParams.get('jwt')).toBe('tok')
    expect(w.emitted('update:visible')).toEqual([[false]])
  })

  it('starts over each time it opens', async () => {
    const w = mountDialog()
    await open(w)
    await holdRow(w, 'crm/deal').get('input').setValue(false)
    await flushPromises()
    await w.setProps({ visible: false })
    await open(w)

    expect(api.namespaceExportPlan).toHaveBeenLastCalledWith({
      select: ['module:crm/lead'],
      depth: 'related',
      without: [],
    })
  })
})
