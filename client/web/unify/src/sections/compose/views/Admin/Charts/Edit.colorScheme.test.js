import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive, h, ref } from 'vue'

// A chart's palette comes from one of two places: the tables compiled into
// lib/js, or the schemes the instance defines, shared or tied to a project, which
// the chart colour scheme API lists and writes. These pin the second half — that
// the picker offers the ones this chart may use, who is offered to manage them,
// and that saving one goes through the API and nothing else. The chart itself
// stays unsaved: adding a palette must not commit whatever else the author has
// in flight.

const route = reactive({
  name: 'admin.charts.edit',
  params: { slug: 'ns', chartID: 'C1' },
  query: {},
})

const router = { push: vi.fn(), replace: vi.fn() }

vi.mock('vue-router', () => ({
  useRoute: () => route,
  useRouter: () => router,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('@planetcrust/human-js', () => {
  class Chart {
    constructor(opts = {}) {
      Object.assign(this, opts)
    }
  }
  return {
    compose: {
      Chart,
      GaugeChart: class extends Chart {},
      FunnelChart: class extends Chart {},
      RadarChart: class extends Chart {},
      CustomChart: class extends Chart {},
    },
    shared: { colorschemes: { tableau: { Tableau10: ['#a', '#b'] } } },
  }
})

let can

const chartStore = {
  findByID: vi.fn(() =>
    Promise.resolve({
      chartID: 'C1',
      name: 'Chart',
      handle: 'chart',
      namespaceID: 'N1',
      meta: {},
      canUpdateChart: true,
      config: { colorScheme: 'custom-1', reports: [{ moduleID: 'M1' }] },
    }),
  ),
  update: vi.fn(),
  create: vi.fn(),
}

vi.mock('@planetcrust/human-vue', () => ({
  useChartStore: () => chartStore,
  useModuleStore: () => ({ set: [], getByID: () => undefined }),
  useHistoryBack: () => vi.fn(),
  useDraftGuard: () => ({ capture: vi.fn(), markSaved: vi.fn(), isDirty: () => false }),
  useRBACStore: () => ({ can: (...a) => can(...a) }),
  // A pass-through conflict: the save runs with no stamp and never opens.
  useSaveConflict: ({ save }) => ({
    run: () => save(undefined),
    overwrite: () => save(undefined),
    reload: vi.fn(),
    keepEditing: vi.fn(),
    open: ref(false),
    conflict: ref(null),
    busy: ref(false),
  }),
  usePresence: () => ({ others: ref([]), count: ref(0) }),
  resourceKind: () => ({ icon: 'pi pi-chart-bar', hue: 'teal' }),
  isHue: () => false,
  ITEM_ICONS: [],
  components: {
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
    CSaveConflictDialog: { name: 'CSaveConflictDialog', template: '<div />' },
    CPresencePill: { name: 'CPresencePill', template: '<div />' },
    CViewContainer: { name: 'CViewContainer', template: '<div><slot /></div>' },
    CEditorSections: { name: 'CEditorSections', template: '<div><slot /></div>' },
    CEditorSection: { name: 'CEditorSection', template: '<div><slot /></div>' },
    CInputDelete: {
      name: 'CInputDelete',
      emits: ['confirm'],
      template: '<button data-testid="scheme-delete" @click="$emit(\'confirm\')" />',
    },
    CInputColorPicker: {
      name: 'CInputColorPicker',
      props: { modelValue: { type: String, default: '' } },
      template: '<span class="color-picker" />',
    },
  },
}))

vi.mock('../../../lib/charts', () => ({
  chartConstructor: c => c,
}))

vi.mock('../../../components/Chart/ChartRenderer.vue', () => ({
  default: {
    name: 'ChartRenderer',
    template: '<div />',
    methods: { updateChart: vi.fn() },
  },
}))

vi.mock('../../../components/Admin/Chart/ChartTranslator.vue', () => ({
  default: { name: 'ChartTranslator', template: '<div />' },
}))

vi.mock('../../../components/Chart/Report/index.js', () => ({
  GenericChart: { name: 'GenericChart', template: '<div />' },
  FunnelChart: { name: 'FunnelChart', template: '<div />' },
  GaugeChart: { name: 'GaugeChart', template: '<div />' },
  RadarChart: { name: 'RadarChart', template: '<div />' },
  CustomChart: { name: 'CustomChart', template: '<div />' },
}))

import Edit from './Edit.vue'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'

// A container that is only in the way: it renders whatever it wraps.
const passthrough = name => ({ name, template: '<div><slot /></div>' })

// The picker, cut down to the two things these tests read off it — the option
// list it was handed, and the header slot the add control lives in.
const SelectStub = {
  name: 'CInputSelect',
  props: { options: { type: Array, default: () => [] }, modelValue: { default: undefined } },
  template: '<div class="select"><slot name="header" /></div>',
}

const DialogStub = {
  name: 'Dialog',
  props: { visible: { type: Boolean, default: false } },
  setup:
    (props, { slots }) =>
    () =>
      props.visible ? h('div', { class: 'dialog' }, [slots.default?.(), slots.footer?.()]) : null,
}

const ButtonStub = {
  name: 'Button',
  props: { label: { type: String, default: '' }, disabled: { type: Boolean, default: false } },
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
}

const InputStub = {
  name: 'InputText',
  props: { modelValue: { type: String, default: '' } },
  emits: ['update:modelValue'],
  template:
    '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)">',
}

let settings
let schemes
let api

function mountEditor(namespace = { namespaceID: 'N1', slug: 'ns' }) {
  return mount(Edit, {
    props: { namespace },
    global: {
      components: { CDialog },
      stubs: {
        teleport: true,
        Teleport: true,
        Form: passthrough('Form'),
        Card: passthrough('Card'),
        CFormGroup: passthrough('CFormGroup'),
        CEditorActions: passthrough('CEditorActions'),
        ButtonGroup: passthrough('ButtonGroup'),
        CInputSelect: SelectStub,
        Dialog: DialogStub,
        Button: ButtonStub,
        InputText: InputStub,
        Textarea: true,
        CInputToggleCard: true,
        ProgressSpinner: true,
        CPermissionsButton: true,
      },
      directives: { tooltip: {}, focus: {} },
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {},
        $SystemAPI: api,
        $Settings: settings,
        $toast: { toastSuccess: vi.fn(), toastWarning: vi.fn(), toastErrorHandler: () => vi.fn() },
        $Auth: { user: {} },
      },
    },
  })
}

// The editor holds its spinner for a beat after the fetch resolves, and the
// whole form is behind it. Every check below reads an element inside that form,
// so a wrapper handed back too early makes an absent control look like a hidden
// one — which is what three of these tests are meant to tell apart.
async function open(namespace) {
  const wrapper = mountEditor(namespace)
  await flushPromises()
  await vi.waitFor(
    () => {
      if (!wrapper.findComponent(SelectStub).exists()) {
        throw new Error('the editor never rendered its form')
      }
    },
    { timeout: 2000 },
  )
  await flushPromises()

  return wrapper
}

beforeEach(() => {
  can = () => true
  vi.clearAllMocks()

  schemes = [{ id: 'custom-1', name: 'Brand', colors: ['#FF00AA', '#00FFD5'] }]
  settings = { get: (k, d) => d, fetch: vi.fn(() => Promise.resolve()) }
  api = {
    chartColorSchemeList: vi.fn(() => Promise.resolve(schemes.map(s => ({ ...s })))),
    chartColorSchemeCreate: vi.fn(({ name, colors, projectID }) => {
      const s = { id: 'custom-9', name, colors, ...(projectID ? { projectID } : {}) }
      schemes = [...schemes, s]
      return Promise.resolve(s)
    }),
    chartColorSchemeUpdate: vi.fn(({ schemeID, name, colors }) => {
      schemes = schemes.map(s => (s.id === schemeID ? { ...s, name, colors } : s))
      return Promise.resolve(schemes.find(s => s.id === schemeID))
    }),
    chartColorSchemeDelete: vi.fn(({ schemeID }) => {
      schemes = schemes.filter(s => s.id !== schemeID)
      return Promise.resolve()
    }),
  }
})

describe('the colour scheme picker', () => {
  it("offers the instance's own schemes ahead of the built-in tables", async () => {
    const wrapper = await open()
    const { options } = wrapper.findComponent(SelectStub).props()

    expect(options.map(o => o.id)).toEqual(['custom-1', 'tableau.Tableau10'])
    expect(options[0].colors).toEqual(['#FF00AA', '#00FFD5'])
  })

  it('offers to add one, and to edit the custom scheme in use', async () => {
    const wrapper = await open()

    expect(wrapper.find('[data-testid="chart-color-scheme-add"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="chart-color-scheme-edit"]').exists()).toBe(true)
  })

  it("lists the schemes for the chart's project when its namespace has one", async () => {
    await open({ namespaceID: 'N1', slug: 'ns', projectID: 'P1' })
    expect(api.chartColorSchemeList).toHaveBeenCalledWith({ projectID: 'P1' })
  })

  it("in a project, offers to add one without settings.manage, and to edit only the project's own", async () => {
    can = () => false
    schemes = [{ id: 'custom-1', name: 'Alpha', colors: ['#000'], projectID: 'P1' }]
    const wrapper = await open({ namespaceID: 'N1', slug: 'ns', projectID: 'P1' })

    expect(wrapper.find('[data-testid="chart-color-scheme-add"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="chart-color-scheme-edit"]').exists()).toBe(true)
  })

  it('in a project, offers no pencil for a shared scheme without settings.manage', async () => {
    can = () => false
    const wrapper = await open({ namespaceID: 'N1', slug: 'ns', projectID: 'P1' })

    expect(wrapper.find('[data-testid="chart-color-scheme-edit"]').exists()).toBe(false)
  })

  it('offers neither without settings.manage', async () => {
    can = () => false
    const wrapper = await open()

    expect(wrapper.find('[data-testid="chart-color-scheme-add"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="chart-color-scheme-edit"]').exists()).toBe(false)
  })

  it('offers no pencil for a built-in scheme, which is not this instance to edit', async () => {
    chartStore.findByID.mockResolvedValueOnce({
      chartID: 'C1',
      name: 'Chart',
      namespaceID: 'N1',
      meta: {},
      canUpdateChart: true,
      config: { colorScheme: 'tableau.Tableau10', reports: [{ moduleID: 'M1' }] },
    })
    const wrapper = await open()

    expect(wrapper.find('[data-testid="chart-color-scheme-edit"]').exists()).toBe(false)
  })
})

describe('saving a custom scheme', () => {
  it('creates the scheme through the API, refreshes the list, and selects it', async () => {
    const wrapper = await open()

    await wrapper.find('[data-testid="chart-color-scheme-add"]').trigger('click')
    await wrapper.find('#colorSchemeName').setValue(' Neon ')
    await wrapper.find('[data-testid="chart-color-scheme-save"]').trigger('click')
    await flushPromises()

    expect(api.chartColorSchemeCreate).toHaveBeenCalledWith({
      name: 'Neon',
      colors: expect.any(Array),
      projectID: undefined,
    })
    expect(settings.fetch).toHaveBeenCalled()
    const { options, modelValue } = wrapper.findComponent(SelectStub).props()
    expect(options.map(o => o.id)).toContain('custom-9')
    expect(modelValue).toBe('custom-9')
  })

  it("ties a scheme made in a project's namespace to that project", async () => {
    const wrapper = await open({ namespaceID: 'N1', slug: 'ns', projectID: 'P1' })

    await wrapper.find('[data-testid="chart-color-scheme-add"]').trigger('click')
    await wrapper.find('#colorSchemeName').setValue('Alpha')
    await wrapper.find('[data-testid="chart-color-scheme-save"]').trigger('click')
    await flushPromises()

    expect(api.chartColorSchemeCreate.mock.calls[0][0].projectID).toBe('P1')
  })

  // The chart is the author's to save. Corteza committed it as a side effect of
  // adding a palette, which takes every other in-flight edit with it.
  it('leaves the chart itself unsaved', async () => {
    const wrapper = await open()

    await wrapper.find('[data-testid="chart-color-scheme-add"]').trigger('click')
    await wrapper.find('#colorSchemeName').setValue('Neon')
    await wrapper.find('[data-testid="chart-color-scheme-save"]').trigger('click')
    await flushPromises()

    expect(chartStore.update).not.toHaveBeenCalled()
    expect(chartStore.create).not.toHaveBeenCalled()
  })

  it('refuses to save a scheme with no name, which nothing could pick out', async () => {
    const wrapper = await open()

    await wrapper.find('[data-testid="chart-color-scheme-add"]').trigger('click')
    await wrapper.find('[data-testid="chart-color-scheme-save"]').trigger('click')
    await flushPromises()

    expect(api.chartColorSchemeCreate).not.toHaveBeenCalled()
  })

  it('replaces the scheme it was opened on rather than adding a second', async () => {
    const wrapper = await open()

    await wrapper.find('[data-testid="chart-color-scheme-edit"]').trigger('click')
    await wrapper.find('#colorSchemeName').setValue('Brand v2')
    await wrapper.find('[data-testid="chart-color-scheme-save"]').trigger('click')
    await flushPromises()

    expect(api.chartColorSchemeCreate).not.toHaveBeenCalled()
    expect(api.chartColorSchemeUpdate).toHaveBeenCalledWith({
      schemeID: 'custom-1',
      name: 'Brand v2',
      colors: ['#FF00AA', '#00FFD5'],
    })
  })
})

describe('deleting a custom scheme', () => {
  it('deletes it through the API and clears the chart that was using it', async () => {
    const wrapper = await open()

    await wrapper.find('[data-testid="chart-color-scheme-edit"]').trigger('click')
    await wrapper.find('[data-testid="scheme-delete"]').trigger('click')
    await flushPromises()

    expect(api.chartColorSchemeDelete).toHaveBeenCalledWith({ schemeID: 'custom-1' })
    expect(wrapper.findComponent(SelectStub).props('modelValue')).toBeUndefined()
  })
})

describe('the report editor', () => {
  // How many metrics a report takes is the chart type's editor to decide.
  it('is bound to the chart and handed its modules, and no metric limit', async () => {
    const wrapper = await open()
    const editor = wrapper.findComponent({ name: 'GenericChart' })

    expect(Object.keys(editor.vm.$attrs).sort()).toEqual(['chart', 'modules', 'onUpdate:chart'])
  })
})
