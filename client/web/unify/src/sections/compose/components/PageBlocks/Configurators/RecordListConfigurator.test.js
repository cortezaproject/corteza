import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

// The record list configurator: the author's presets and summaries are listed
// whether or not users may add their own, a module change clears every field
// list, wrapped columns are picked by name, and an untouched draft stays clean.

const DEALS = '100001'
const LEADS = '100002'

const module = (moduleID, names) => ({
  moduleID,
  name: moduleID,
  fields: names.map((name, i) => ({
    fieldID: `${moduleID}${i}`,
    name,
    label: name,
    kind: 'String',
  })),
  systemFields: () => [],
})

const MODULES = { [DEALS]: module(DEALS, ['name', 'stage']), [LEADS]: module(LEADS, ['email']) }

vi.mock('@planetcrust/human-vue', () => ({
  components: { CInputSelect: { name: 'CInputSelect', template: '<div />' } },
  useModuleStore: () => ({ getByID: id => MODULES[id] }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {}, queryFields: [] }),
}))
vi.mock('@/sections/compose/components/Common/RecordListFilter.vue', () => ({
  default: { name: 'RecordListFilter', template: '<div />' },
}))

import RecordListConfigurator from './RecordListConfigurator.vue'

const passthrough = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

function mountConfigurator(options, { plain = false } = {}) {
  const blockDraft = ref(
    plain
      ? { kind: 'RecordList', options }
      : compose.PageBlockMaker({ kind: 'RecordList', options }),
  )
  const w = mount(RecordListConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P0' } },
    global: {
      provide: { blockDraft },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      stubs: {
        CInputModule: passthrough('CInputModule', ['modelValue']),
        CInputModuleField: passthrough('CInputModuleField', ['modelValue']),
        CFormGroup: passthrough('CFormGroup', ['label', 'description']),
        CFormSection: passthrough('CFormSection', ['title']),
        CInputToggleCard: passthrough('CInputToggleCard', ['modelValue', 'label']),
        CFieldPicker: passthrough('CFieldPicker', ['allFields', 'modelValue']),
        CListDetail: passthrough('CListDetail', ['modelValue']),
        CFormList: passthrough('CFormList', ['modelValue']),
        CInputExpression: passthrough('CInputExpression'),
        CExpressionHint: passthrough('CExpressionHint'),
        CInputRole: passthrough('CInputRole'),
        InputNumber: passthrough('InputNumber', ['modelValue', 'min']),
        InputText: passthrough('InputText'),
        CInputSelect: passthrough('CInputSelect', ['modelValue', 'options']),
        Checkbox: passthrough('Checkbox'),
        Button: passthrough('Button'),
      },
    },
  })
  return { w, blockDraft }
}

const groupLabels = w => w.findAllComponents({ name: 'CFormGroup' }).map(g => g.props('label'))
const toggleLabels = w =>
  w.findAllComponents({ name: 'CInputToggleCard' }).map(g => g.props('label'))

describe('RecordListConfigurator presets and summaries', () => {
  it("lists the author's presets and summaries while users may not add their own", () => {
    const { w } = mountConfigurator({ moduleID: DEALS })
    expect(groupLabels(w)).toContain('block.recordList.record.presetsList')
    expect(groupLabels(w)).toContain('block.recordList.record.summariesList')
  })

  it('names the switches for what they allow users', () => {
    const { w } = mountConfigurator({ moduleID: DEALS })
    expect(toggleLabels(w)).toContain('block.recordList.record.customFilterPresets')
    expect(toggleLabels(w)).toContain('block.recordList.record.customSummaries')
  })
})

describe('RecordListConfigurator module change', () => {
  it('clears the edit fields with the other field lists', async () => {
    const { blockDraft } = mountConfigurator({
      moduleID: DEALS,
      fields: ['name'],
      editFields: ['name'],
      inlineEditFields: ['name'],
    })
    blockDraft.value.options.moduleID = LEADS
    await flushPromises()
    expect(blockDraft.value.options.fields).toEqual([])
    expect(blockDraft.value.options.editFields).toEqual([])
    expect(blockDraft.value.options.inlineEditFields).toEqual([])
  })

  it('empties the pickers the cleared lists feed', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: DEALS,
      fields: ['name'],
      editable: true,
      editFields: ['name'],
    })
    const state = w.vm.$.setupState
    expect(state.selectedEditFieldNames).toEqual(['name'])
    blockDraft.value.options.moduleID = LEADS
    await flushPromises()
    expect(state.selectedFieldNames).toEqual([])
    expect(state.selectedEditFieldNames).toEqual([])
  })
})

describe('RecordListConfigurator wrapped columns', () => {
  const wrappedPicker = w =>
    w
      .findAllComponents({ name: 'CFieldPicker' })
      .find(p => p.attributes('data-test-id') === 'wrapped-fields')

  it('shows stored field IDs as names and writes names', async () => {
    const { w, blockDraft } = mountConfigurator({
      moduleID: DEALS,
      textStyles: { wrappedFields: [`${DEALS}1`] },
    })
    const picker = wrappedPicker(w)
    expect(picker.props('modelValue')).toEqual(['stage'])

    picker.vm.$emit('update:model-value', ['name', 'stage'])
    await flushPromises()
    expect(blockDraft.value.options.textStyles.wrappedFields).toEqual(['name', 'stage'])
  })
})

describe('RecordListConfigurator defaults', () => {
  it('shows submit as the search mode of a block that stores none', () => {
    expect(mountConfigurator({ moduleID: DEALS }).w.vm.$.setupState.searchSubmitMode).toBe('submit')
    const stored = mountConfigurator({ moduleID: DEALS }, { plain: true })
    expect(stored.w.vm.$.setupState.searchSubmitMode).toBe('submit')
  })

  it('lets the author pick 0 records per page (All)', () => {
    const { w } = mountConfigurator({ moduleID: DEALS, perPage: 0 })
    const input = w.findComponent({ name: 'InputNumber' })
    expect(input.props('min')).toBe(0)
    expect(input.props('modelValue')).toBe(0)
  })

  it('opens without touching the options', async () => {
    const options = {
      moduleID: DEALS,
      fields: ['name'],
      editFields: ['name'],
      textStyles: { wrappedFields: [`${DEALS}0`] },
    }
    const { blockDraft } = mountConfigurator(options)
    const before = JSON.stringify(blockDraft.value.options)
    await flushPromises()
    expect(JSON.stringify(blockDraft.value.options)).toBe(before)
  })
})
