import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'

// A field can ask to stay out of the form: `hidden` always, or `visibleWhen`
// only while a sibling argument holds a given value. The Render Template step
// uses both — Document Type is hidden and auto-resolved, Options show only for
// PDF output.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k: string) => k }),
}))

import { useSegmentForm } from './useSegmentForm'

function hiddenMap(segments: any[], values: Record<string, any> = {}) {
  let inputs: any[] = []

  const Probe = defineComponent({
    setup() {
      const { processedSegments } = useSegmentForm({
        segments: () => segments,
        parameters: () => [],
        getValue: (a: string) => values[a] ?? null,
        getAggregateValue: () => null,
        onUpdate: () => {},
      })
      inputs = processedSegments.value.flatMap(s => s.sections.flatMap((sec: any) => sec.inputs))
      return {}
    },
    template: '<div/>',
  })

  mount(Probe)
  return Object.fromEntries(inputs.map(i => [i.argument, i.hidden]))
}

const SEGMENTS = [
  {
    sections: [
      {
        elements: [
          { input: { type: 'DocumentType', argument: 'documentType', hidden: true } },
          {
            input: {
              type: 'RenderOptions',
              argument: 'options',
              context: { visibleWhen: { documentType: 'application/pdf' } },
            },
          },
        ],
      },
    ],
  },
]

describe('useSegmentForm hidden', () => {
  it('always hides an input marked hidden', () => {
    expect(hiddenMap(SEGMENTS).documentType).toBe(true)
  })

  it('hides a visibleWhen input until the source holds the required value', () => {
    expect(hiddenMap(SEGMENTS, { documentType: 'text/html' }).options).toBe(true)
    expect(hiddenMap(SEGMENTS, {}).options).toBe(true)
    expect(hiddenMap(SEGMENTS, { documentType: 'application/pdf' }).options).toBe(false)
  })
})
