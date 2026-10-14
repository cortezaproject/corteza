import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'

// How many metrics a report takes is up to the chart type's editor: bar, line,
// pie, doughnut, scatter and radar take any number, funnel and gauge take one.
// Each editor is mounted the way the chart editor mounts it — chart and
// modules, nothing else.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k }),
}))

vi.mock('@/sections/compose/composables/useExpressionScope', () => ({
  useExpressionScope: () => ({ scope: ref({}) }),
}))

import { compose } from '@planetcrust/human-js'
import { GenericChart, RadarChart, FunnelChart, GaugeChart } from './index.js'

// The metric list, showing every metric's editor and whether it offers removal.
const ListDetailStub = {
  name: 'CListDetail',
  props: ['modelValue', 'selected', 'hideRemove'],
  template: `
    <div class="list" :data-hide-remove="!!hideRemove">
      <div v-for="(m, i) in modelValue" :key="i" class="metric">
        <slot name="item" :item="m" :index="i" :selected="i === selected" />
        <slot name="detail" :item="m" :index="i" />
      </div>
    </div>`,
}

// A labelled group: its header actions, then its body.
const FormGroupStub = {
  name: 'CFormGroup',
  props: ['label'],
  template: '<div class="group"><slot name="actions" /><slot /></div>',
}

// An editor section card: its header actions, then its body.
const SectionStub = {
  name: 'CEditorSection',
  template: '<section class="section"><slot name="actions" /><slot /></section>',
}

const ButtonStub = {
  name: 'Button',
  props: { label: { type: String, default: '' } },
  emits: ['click'],
  template: '<button @click="$emit(\'click\')">{{ label }}</button>',
}

function mountEditor(editor, chart, metricCount) {
  const report = ref({
    ...chart.defReport(),
    moduleID: 'M1',
    metrics: Array.from({ length: metricCount }, () => chart.defMetric()),
  })
  const wrapper = mount(editor, {
    props: {
      chart,
      modules: [{ moduleID: 'M1', fields: [] }],
    },
    global: {
      provide: { reportDraft: report },
      stubs: {
        CEditorSection: SectionStub,
        CListDetail: ListDetailStub,
        CFormGroup: FormGroupStub,
        Button: ButtonStub,
        NumberFormatting: true,
      },
      mocks: { $t: k => k },
      config: { warnHandler: () => {} },
    },
  })
  return { wrapper, report }
}

// The Add beside the metric list's label.
const addButton = wrapper =>
  wrapper
    .findAll('.group')
    .find(g => g.find('.list').exists())
    .findAll(':scope > button')
    .find(b => b.text() === 'general.label.add')

describe('metrics per chart type', () => {
  it.each([
    ['GenericChart', GenericChart, compose.Chart],
    ['RadarChart', RadarChart, compose.RadarChart],
  ])('%s offers another metric past the first', async (_, editor, Chart) => {
    const { wrapper, report } = mountEditor(editor, new Chart(), 2)

    const add = addButton(wrapper)
    expect(add).toBeDefined()

    await add.trigger('click')
    expect(report.value.metrics).toHaveLength(3)
  })

  it.each([
    ['FunnelChart', FunnelChart, compose.FunnelChart],
    ['GaugeChart', GaugeChart, compose.GaugeChart],
  ])('%s stops at one metric', (_, editor, Chart) => {
    const { wrapper } = mountEditor(editor, new Chart(), 1)

    expect(addButton(wrapper)).toBeUndefined()
  })
})

describe('metric list', () => {
  it('offers removal only while more than one metric is left', async () => {
    const { wrapper, report } = mountEditor(GenericChart, new compose.Chart(), 2)
    const list = () => wrapper.find('.section .list')

    expect(list().attributes('data-hide-remove')).toBe('false')
    expect(wrapper.findAll('.section .metric')).toHaveLength(2)

    report.value.metrics.splice(0, 1)
    await wrapper.vm.$nextTick()

    expect(list().attributes('data-hide-remove')).toBe('true')
  })
})
