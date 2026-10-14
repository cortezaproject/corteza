import { describe, it, expect } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import CListDetail from './CListDetail.vue'

const make = (...labels: string[]) => labels.map(label => ({ label }))

// A host binding both models, the way an editor does.
const mountHost = (initial: { label: string }[], selected = 0) => {
  const items = ref(initial)
  const sel = ref(selected)
  const Host = defineComponent({
    setup: () => () =>
      h(
        CListDetail,
        {
          modelValue: items.value,
          'onUpdate:modelValue': (v: any) => (items.value = v),
          selected: sel.value,
          'onUpdate:selected': (v: number) => (sel.value = v),
          draggable: true,
        },
        {
          item: ({ item, selected }: any) => h('span', { 'data-sel': selected }, item.label),
          detail: ({ item, index }: any) => h('p', { 'data-detail': index }, item.label),
          empty: () => 'Pick one',
        },
      ),
  })
  const w = mount(Host)
  return { w, items, sel }
}

const detail = (w: any) => w.find('[data-list-detail-part="detail"]')
const list = (w: any) => w.findComponent({ name: 'CFormItemList' })

describe('CListDetail', () => {
  it('shows the selected item in the detail pane and marks it in the list', () => {
    const { w } = mountHost(make('A', 'B', 'C'), 1)
    expect(detail(w).find('[data-detail]').text()).toBe('B')
    expect(w.findAll('[data-sel="true"]').map(x => x.text())).toEqual(['B'])
  })

  it('selects an item clicked in the list', async () => {
    const { w, sel } = mountHost(make('A', 'B', 'C'))
    list(w).vm.$emit('select', null, 2)
    await nextTick()
    expect(sel.value).toBe(2)
    expect(detail(w).text()).toBe('C')
  })

  it('keeps the same item selected through a reorder', async () => {
    const { w, items, sel } = mountHost(make('A', 'B', 'C'), 0)
    const [a, b, c] = items.value
    list(w).vm.$emit('reorder', [b, c, a])
    await nextTick()
    expect(items.value.map(i => i.label)).toEqual(['B', 'C', 'A'])
    expect(sel.value).toBe(2)
    expect(detail(w).text()).toBe('A')
  })

  it('emits a new array on remove and moves the selection to a neighbour', async () => {
    const { w, items, sel } = mountHost(make('A', 'B', 'C'), 1)
    const before = items.value
    list(w).vm.$emit('remove', null, 1)
    await nextTick()
    expect(items.value).not.toBe(before)
    expect(items.value.map(i => i.label)).toEqual(['A', 'C'])
    expect(sel.value).toBe(1)
    expect(detail(w).text()).toBe('C')

    list(w).vm.$emit('remove', null, 0)
    await nextTick()
    expect(sel.value).toBe(0)
    expect(detail(w).text()).toBe('C')
  })

  it('stays on the selected item when one before it is removed', async () => {
    const { w, sel } = mountHost(make('A', 'B', 'C', 'D'), 2)
    list(w).vm.$emit('remove', null, 0)
    await nextTick()
    expect(sel.value).toBe(1)
    expect(detail(w).text()).toBe('C')
  })

  it('steps back when the last item is selected and removed', async () => {
    const { w, sel } = mountHost(make('A', 'B'), 1)
    list(w).vm.$emit('remove', null, 1)
    await nextTick()
    expect(sel.value).toBe(0)
    expect(detail(w).text()).toBe('A')
  })

  it('shows the empty slot once nothing is left', async () => {
    const { w, sel } = mountHost(make('A'), 0)
    list(w).vm.$emit('remove', null, 0)
    await nextTick()
    expect(sel.value).toBe(-1)
    expect(detail(w).text()).toBe('Pick one')
  })

  it('selects the first item when one arrives in an empty list', async () => {
    const { w, items, sel } = mountHost([], -1)
    items.value = make('A')
    await nextTick()
    await nextTick()
    expect(sel.value).toBe(0)
    expect(detail(w).text()).toBe('A')
  })
})
