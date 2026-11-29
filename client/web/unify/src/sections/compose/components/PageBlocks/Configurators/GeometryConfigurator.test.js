import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

vi.mock('@planetcrust/human-vue', async () => ({
  components: {
    CInputColorPicker: { name: 'CInputColorPicker', props: ['modelValue'], template: '<div />' },
    CInputToggleCard: {
      name: 'CInputToggleCard',
      props: ['modelValue', 'label'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
    CMap: { name: 'CMap', props: ['center'], template: '<div />' },
    CInputSelect: {
      name: 'CInputSelect',
      props: ['modelValue', 'options', 'inputId', 'disabled'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
  },
  mapGeo: await vi.importActual('@planetcrust/human-vue/src/components/map/geo'),
  useModuleStore: () => ({ getByID: () => null }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: {} }),
}))

import GeometryConfigurator from './GeometryConfigurator.vue'

const stub = (name, props = []) => ({ name, props, template: '<div><slot /></div>' })

const ModulePickerStub = { name: 'CInputModule', props: ['modelValue'], template: '<div />' }

// Renders every feed's editor, as the open detail pane does for the selected one
const ListDetailStub = {
  name: 'CListDetail',
  props: ['modelValue', 'selected'],
  template:
    '<div><template v-for="(item, index) in modelValue" :key="index"><slot name="detail" :item="item" :index="index" /></template></div>',
}

function mountConfigurator(options) {
  const blockDraft = ref(new compose.PageBlockGeometry({ kind: 'Geometry', options }))

  const wrapper = mount(GeometryConfigurator, {
    props: { namespace: { namespaceID: 'N1' } },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CFormSection: stub('CFormSection', ['title']),
        CFormGroup: stub('CFormGroup', ['label']),
        CListDetail: ListDetailStub,
        Button: stub('Button'),
        Select: stub('Select'),
        Slider: stub('Slider'),
        Checkbox: { name: 'Checkbox', props: ['modelValue'], template: '<input />' },
        CInputModule: ModulePickerStub,
        CInputModuleField: stub('CInputModuleField', ['modelValue']),
        CInputExpression: stub('CInputExpression', ['modelValue']),
        CExpressionHint: stub('CExpressionHint'),
      },
    },
  })

  return { blockDraft, wrapper }
}

const feed = {
  resource: 'compose:record',
  geometryField: 'location',
  titleField: 'name',
  options: { moduleID: 'M1', prefilter: 'active = true', color: '#ff0000' },
}

describe('GeometryConfigurator feed module', () => {
  it('drops the fields of the module a feed leaves', () => {
    const { blockDraft, wrapper } = mountConfigurator({ feeds: [feed] })

    wrapper.getComponent(ModulePickerStub).vm.$emit('update:modelValue', 'M2')

    const [changed] = blockDraft.value.options.feeds
    expect(changed.options.moduleID).toBe('M2')
    expect(changed.geometryField).toBe('')
    expect(changed.titleField).toBe('')
    expect(changed.options.prefilter).toBe('active = true')
    expect(changed.options.color).toBe('#ff0000')
  })

  it('keeps the fields when the same module is picked again', () => {
    const { blockDraft, wrapper } = mountConfigurator({ feeds: [feed] })

    wrapper.getComponent(ModulePickerStub).vm.$emit('update:modelValue', 'M1')

    const [same] = blockDraft.value.options.feeds
    expect(same.geometryField).toBe('location')
    expect(same.titleField).toBe('name')
  })
})

describe('GeometryConfigurator center', () => {
  it('opens on the block default when the draft has no center', () => {
    const { blockDraft, wrapper } = mountConfigurator({})
    blockDraft.value.options.center = []

    return wrapper.vm.$nextTick().then(() => {
      expect(wrapper.getComponent({ name: 'CMap' }).props('center')).toEqual([
        ...compose.PageBlockGeometry.defaultCenter,
      ])
    })
  })
})

describe('geometry configurator navigation', () => {
  const toggle = w =>
    w
      .findAllComponents({ name: 'CInputToggleCard' })
      .find(c => c.props('label') === 'block.geometry.enableRecordPageNavigation')

  it('shows navigation on unless the block switches it off', () => {
    expect(toggle(mountConfigurator({}).wrapper).props('modelValue')).toBe(true)
    expect(
      toggle(mountConfigurator({ enableRecordPageNavigation: false }).wrapper).props('modelValue'),
    ).toBe(false)
  })

  it('writes the navigation option when switched', async () => {
    const { blockDraft, wrapper } = mountConfigurator({})
    await toggle(wrapper).vm.$emit('update:modelValue', false)
    expect(blockDraft.value.options.enableRecordPageNavigation).toBe(false)
  })
})

describe('GeometryConfigurator shapes and lines', () => {
  const select = (wrapper, id) =>
    wrapper.findAllComponents({ name: 'CInputSelect' }).find(c => c.props('inputId') === id)

  it('opens a feed saved with the polygon switch as an outline, without changing it', () => {
    const { blockDraft, wrapper } = mountConfigurator({
      feeds: [{ ...feed, displayPolygon: true }],
    })
    const before = JSON.stringify(blockDraft.value.options.feeds)

    expect(select(wrapper, 'connect-0').props('modelValue')).toBe('polygon')
    expect(select(wrapper, 'marker-shape-0').props('modelValue')).toBe('pin')
    expect(JSON.stringify(blockDraft.value.options.feeds)).toBe(before)
  })

  it('writes the shape and the polygon switch together', () => {
    const { blockDraft, wrapper } = mountConfigurator({
      feeds: [{ ...feed, displayPolygon: true }],
    })

    select(wrapper, 'connect-0').vm.$emit('update:modelValue', 'line')
    expect(blockDraft.value.options.feeds[0]).toMatchObject({
      shape: 'line',
      displayPolygon: false,
    })

    select(wrapper, 'connect-0').vm.$emit('update:modelValue', 'polygon')
    expect(blockDraft.value.options.feeds[0]).toMatchObject({
      shape: 'polygon',
      displayPolygon: true,
    })
  })

  it('writes the marker shape', () => {
    const { blockDraft, wrapper } = mountConfigurator({ feeds: [feed] })
    select(wrapper, 'marker-shape-0').vm.$emit('update:modelValue', 'triangle')
    expect(blockDraft.value.options.feeds[0].markerShape).toBe('triangle')
  })

  it('offers the sort field only for a line', async () => {
    const { wrapper } = mountConfigurator({ feeds: [{ ...feed, shape: 'line', sortField: 'seq' }] })
    const sortPickers = () =>
      wrapper
        .findAllComponents({ name: 'CInputModuleField' })
        .filter(c => c.props('modelValue') === 'seq')
    expect(sortPickers()).toHaveLength(1)

    select(wrapper, 'connect-0').vm.$emit('update:modelValue', 'polygon')
    await wrapper.vm.$nextTick()
    expect(sortPickers()).toHaveLength(0)
  })

  it('writes the fill opacity as a fraction', async () => {
    const { blockDraft, wrapper } = mountConfigurator({ feeds: [{ ...feed, shape: 'polygon' }] })
    const slider = wrapper
      .findAllComponents({ name: 'Slider' })
      .find(c => c.attributes('step') === '5' || c.vm.$attrs.step === 5)
    expect(slider).toBeTruthy()
    slider.vm.$emit('update:modelValue', 40)
    expect(blockDraft.value.options.feeds[0].options.fillOpacity).toBe(0.4)
  })
})
