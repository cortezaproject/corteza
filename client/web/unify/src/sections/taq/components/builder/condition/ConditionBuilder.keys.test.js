import { describe, it, expect, vi } from 'vitest'
import { defineComponent, h, onMounted, ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'

// A condition row stays the same component while it is edited, so the field
// being typed into keeps the focus; deleting a row keeps the others in place.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

let mounts = 0
vi.mock('./ConditionRow.vue', () => ({
  default: {
    name: 'ConditionRow',
    props: ['node', 'edgeId', 'rowIndex'],
    emits: ['update', 'delete', 'toggleReference'],
    setup() {
      onMounted(() => mounts++)
      return {}
    },
    template: '<div class="row">{{ node.args[0].symbol }}</div>',
  },
}))

import ConditionBuilder from './ConditionBuilder.vue'

const row = symbol => ({
  ref: 'eq',
  args: [{ symbol, meta: {} }, { value: { '@type': 'String', '@value': '' } }],
})

function mountBound(initial) {
  const model = ref(initial)
  const wrapper = mount(
    defineComponent({
      setup: () => () =>
        h(ConditionBuilder, {
          modelValue: model.value,
          'onUpdate:modelValue': v => (model.value = v),
        }),
    }),
    { global: { stubs: { Button: { template: '<button />' } }, mocks: { $t: k => k } } },
  )
  return { wrapper, model }
}

const rows = wrapper => wrapper.findAllComponents({ name: 'ConditionRow' })

describe('condition builder row keys', () => {
  it('keeps a row mounted while its symbol is typed', async () => {
    mounts = 0
    const { wrapper } = mountBound({ ref: 'and', args: [row('a'), row('b')] })
    await flushPromises()
    expect(mounts).toBe(2)

    for (const symbol of ['a.', 'a.n', 'a.na']) {
      rows(wrapper)[0].vm.$emit('update', row(symbol))
      await flushPromises()
    }

    expect(rows(wrapper)[0].text()).toBe('a.na')
    expect(mounts).toBe(2)
  })

  it('keeps the remaining rows mounted when one is deleted', async () => {
    mounts = 0
    const { wrapper } = mountBound({ ref: 'and', args: [row('a'), row('b'), row('c')] })
    await flushPromises()
    const third = rows(wrapper)[2].vm.$.uid

    rows(wrapper)[0].vm.$emit('delete')
    await flushPromises()

    expect(rows(wrapper).map(r => r.text())).toEqual(['b', 'c'])
    expect(rows(wrapper)[1].vm.$.uid).toBe(third)
    expect(mounts).toBe(3)
  })
})
