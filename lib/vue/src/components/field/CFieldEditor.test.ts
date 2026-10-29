import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import CFieldEditor from './CFieldEditor.vue'

// Stub registry so sub-editor is a simple sync component — no async loading
vi.mock('./registry', () => ({
  resolveFieldEditor: () =>
    defineComponent({
      props: ['field', 'modelValue', 'disabled', 'namespace', 'richTextMinHeight', 'canAddRecord'],
      emits: ['update:modelValue', 'add-record'],
      template:
        '<input data-testid="sub-editor" :data-min-height="richTextMinHeight" :data-can-add="canAddRecord" :value="modelValue" :disabled="disabled || undefined" @input="$emit(\'update:modelValue\', $event.target.value)" @click="$emit(\'add-record\')"/>',
    }),
}))

function field(overrides: Record<string, unknown> = {}) {
  return { kind: 'String', isMulti: false, options: {}, ...overrides }
}

async function mountEditor(props: Record<string, unknown>) {
  const wrapper = mount(CFieldEditor, { props })
  await flushPromises()
  return wrapper
}

describe('CFieldEditor', () => {
  describe('single value (non-multi)', () => {
    it('renders the sub-editor', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: 'hello' })
      expect(wrapper.find('[data-testid="sub-editor"]').exists()).toBe(true)
    })

    it('passes modelValue to sub-editor', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: 'test-value' })
      expect((wrapper.find('[data-testid="sub-editor"]').element as HTMLInputElement).value).toBe(
        'test-value',
      )
    })

    it('emits update:modelValue when sub-editor emits', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: '' })
      await wrapper.find('[data-testid="sub-editor"]').setValue('new-val')
      expect(wrapper.emitted('update:modelValue')![0]).toEqual(['new-val'])
    })

    it('passes disabled=true to sub-editor', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: '', disabled: true })
      expect(wrapper.find('[data-testid="sub-editor"]').attributes('disabled')).toBeDefined()
    })

    it('passes disabled=false (no attribute) when not disabled', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: '', disabled: false })
      expect(wrapper.find('[data-testid="sub-editor"]').attributes('disabled')).toBeUndefined()
    })
  })

  describe('multi value', () => {
    it('renders one sub-editor per value', async () => {
      const wrapper = await mountEditor({
        field: field({ isMulti: true }),
        modelValue: ['a', 'b', 'c'],
      })
      expect(wrapper.findAll('[data-testid="sub-editor"]')).toHaveLength(3)
    })

    it('emits updated array when value changes in one entry', async () => {
      const wrapper = await mountEditor({
        field: field({ isMulti: true }),
        modelValue: ['a', 'b'],
      })
      const editors = wrapper.findAll('[data-testid="sub-editor"]')
      await editors[0].setValue('x')
      const emitted = wrapper.emitted('update:modelValue')!
      expect(emitted[emitted.length - 1][0]).toEqual(['x', 'b'])
    })

    it('adds empty entry and emits when add button clicked', async () => {
      const wrapper = await mountEditor({
        field: field({ isMulti: true }),
        modelValue: ['a'],
      })
      const buttons = wrapper.findAll('button')
      await buttons[buttons.length - 1].trigger('click') // last button = add
      const emitted = wrapper.emitted('update:modelValue')!
      const last = emitted[emitted.length - 1][0] as string[]
      expect(last).toHaveLength(2)
      expect(last[1]).toBe('')
    })

    it('removes entry and emits remaining values', async () => {
      const wrapper = await mountEditor({
        field: field({ isMulti: true }),
        modelValue: ['a', 'b', 'c'],
        allowEmpty: true,
      })
      const buttons = wrapper.findAll('button')
      await buttons[0].trigger('click') // first button = remove first entry
      const emitted = wrapper.emitted('update:modelValue')!
      expect(emitted[emitted.length - 1][0]).toEqual(['b', 'c'])
    })

    it('keeps one empty entry when last item removed with allowEmpty=false', async () => {
      const wrapper = await mountEditor({
        field: field({ isMulti: true }),
        modelValue: ['only'],
        allowEmpty: false,
      })
      const buttons = wrapper.findAll('button')
      await buttons[0].trigger('click')
      const emitted = wrapper.emitted('update:modelValue')!
      const last = emitted[emitted.length - 1][0] as string[]
      expect(last).toEqual([''])
    })
  })

  describe('multiAbsorbing', () => {
    it('File field: renders single sub-editor receiving the full array', async () => {
      const wrapper = await mountEditor({
        field: field({ kind: 'File' }),
        modelValue: ['att1', 'att2'],
      })
      // Only one sub-editor, no per-entry loop
      expect(wrapper.findAll('[data-testid="sub-editor"]')).toHaveLength(1)
      // No add/remove buttons
      expect(wrapper.findAll('button')).toHaveLength(0)
    })

    it('Select+multiple is multi-absorbing', async () => {
      const wrapper = await mountEditor({
        field: field({ kind: 'Select', isMulti: true, options: { selectType: 'multiple' } }),
        modelValue: ['x', 'y'],
      })
      expect(wrapper.findAll('[data-testid="sub-editor"]')).toHaveLength(1)
      expect(wrapper.findAll('button')).toHaveLength(0)
    })

    it('multiAbsorbing editor emits update:modelValue directly', async () => {
      const wrapper = await mountEditor({
        field: field({ kind: 'File' }),
        modelValue: ['a'],
      })
      await wrapper.find('[data-testid="sub-editor"]').setValue('new')
      expect(wrapper.emitted('update:modelValue')![0]).toEqual(['new'])
    })
  })
})

// A full record form gives a rich text field room; every other place a field
// editor appears (inline, filters, bulk edit) leaves it compact.
describe('CFieldEditor rich text height', () => {
  const heights = (w: Awaited<ReturnType<typeof mountEditor>>) =>
    w.findAll('[data-testid="sub-editor"]').map(e => e.attributes('data-min-height'))

  it('hands the height to a String editor', async () => {
    const w = await mountEditor({ field: field(), richTextMinHeight: '8rem' })
    expect(heights(w)).toEqual(['8rem'])
  })

  it('hands it to every entry of a multi-value String field', async () => {
    const w = await mountEditor({
      field: field({ isMulti: true }),
      modelValue: ['a', 'b'],
      richTextMinHeight: '8rem',
    })
    expect(heights(w)).toEqual(['8rem', '8rem'])
  })

  it('keeps it off the editors of other kinds', async () => {
    const w = await mountEditor({ field: field({ kind: 'Number' }), richTextMinHeight: '8rem' })
    expect(heights(w)).toEqual([undefined])
  })

  it('passes nothing when the form asks for nothing', async () => {
    const w = await mountEditor({ field: field() })
    expect(heights(w)).toEqual([undefined])
  })

  describe('adding a related record', () => {
    const record = (overrides: Record<string, unknown> = {}) =>
      field({ kind: 'Record', options: { moduleID: 'M2' }, ...overrides })

    it('tells a Record editor it may offer to add a record, and relays its request', async () => {
      const wrapper = await mountEditor({ field: record(), modelValue: '', canAddRecord: true })
      const sub = wrapper.find('[data-testid="sub-editor"]')
      expect(sub.attributes('data-can-add')).toBe('true')

      await sub.trigger('click')
      expect(wrapper.emitted('add-record')).toHaveLength(1)
    })

    it('offers it on each entry of a multi-value Record field', async () => {
      const wrapper = await mountEditor({
        field: record({ isMulti: true }),
        modelValue: ['a', 'b'],
        canAddRecord: true,
      })
      const subs = wrapper.findAll('[data-testid="sub-editor"]')
      expect(subs.map(s => s.attributes('data-can-add'))).toEqual(['true', 'true'])
    })

    it('does not hand it to an editor of another kind', async () => {
      const wrapper = await mountEditor({ field: field(), modelValue: '', canAddRecord: true })
      const sub = wrapper.find('[data-testid="sub-editor"]')
      expect(sub.attributes('data-can-add')).toBeUndefined()

      await sub.trigger('click')
      expect(wrapper.emitted('add-record')).toBeUndefined()
    })
  })
})
