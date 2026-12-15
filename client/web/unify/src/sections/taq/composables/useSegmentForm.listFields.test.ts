import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'

// A field-value input whose context asks to list its fields gets `listFields`
// beside the namespace and module it depends on: Create Record's Values lists
// every field of the module, Update and Clone Record's do not.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k: string) => k }),
}))

import { useSegmentForm } from './useSegmentForm'

function contextProps(context: any) {
  let inputs: any[] = []
  const Probe = defineComponent({
    setup() {
      const { processedSegments } = useSegmentForm({
        segments: () => [
          {
            sections: [
              { elements: [{ input: { type: 'FieldValueMap', argument: 'values', context } }] },
            ],
          },
        ],
        parameters: () => [],
        getValue: (a: string) => ({ namespace: '1', module: '2' })[a] ?? null,
        getAggregateValue: () => null,
        onUpdate: () => {},
      })
      inputs = processedSegments.value.flatMap(s => s.sections.flatMap((sec: any) => sec.inputs))
      return {}
    },
    template: '<div/>',
  })
  mount(Probe)
  return inputs[0].contextProps
}

const DEPENDS = { dependsOn: { namespaceID: 'namespace', moduleID: 'module' } }

describe('useSegmentForm — listFields', () => {
  it('hands listFields to the input beside its dependencies', () => {
    expect(contextProps({ ...DEPENDS, listFields: true })).toEqual({
      namespaceID: '1',
      moduleID: '2',
      listFields: true,
    })
  })

  it('leaves it out when the context does not ask', () => {
    expect(contextProps(DEPENDS)).toEqual({ namespaceID: '1', moduleID: '2' })
    expect(contextProps(undefined)).toEqual({})
  })
})
