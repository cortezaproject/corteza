import { describe, expect, it } from 'vitest'
import { defineComponent, h, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { agentScreen, useAgentScreen } from './useAgentScreen'

const Screen = defineComponent({
  props: { name: { type: String, required: true } },
  setup(props) {
    const steps = ref(1)
    useAgentScreen(() => ({ kind: 'taq', name: props.name, steps: steps.value }))
    return { steps }
  },
  render: () => h('div'),
})

describe('useAgentScreen', () => {
  it('reports what mounted screens show, current at the time of asking, and forgets them on unmount', async () => {
    const a = mount(Screen, { props: { name: 'Nightly sync' } })
    expect(agentScreen()).toEqual([{ kind: 'taq', name: 'Nightly sync', steps: 1 }])
    ;(a.vm as any).steps = 4
    expect(agentScreen()).toEqual([{ kind: 'taq', name: 'Nightly sync', steps: 4 }])

    a.unmount()
    expect(agentScreen()).toEqual([])
  })

  it('leaves out a screen that cannot describe itself yet', () => {
    const Broken = defineComponent({
      setup() {
        useAgentScreen(() => {
          throw new Error('not loaded')
        })
      },
      render: () => h('div'),
    })
    const w = mount(Broken)
    expect(agentScreen()).toEqual([])
    w.unmount()
  })
})
