import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import CFieldRecordEditor from './CFieldRecordEditor.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('../../../stores/useModuleStore', () => ({
  useModuleStore: () => ({ getByID: () => null }),
}))
vi.mock('../../../stores/useRecordStore', () => ({
  useRecordStore: () => ({ getByID: () => null, resolveRecordLabels: () => {} }),
}))

const field = (overrides: Record<string, unknown> = {}) => ({
  name: 'project',
  kind: 'Record',
  isMulti: false,
  options: { moduleID: 'M2', labelField: 'name' },
  ...overrides,
})

function mountEditor(props: Record<string, unknown>, provide: Record<string, unknown> = {}) {
  return mount(CFieldRecordEditor, {
    props: { modelValue: '', ...props },
    global: {
      provide: {
        $ComposeAPI: {
          recordListCancellable: () => ({
            response: () => Promise.resolve({ set: [] }),
            cancel: () => {},
          }),
        },
        ...provide,
      },
      directives: { tooltip: {} },
      mocks: { $t: (k: string) => k },
      stubs: {
        CInputRecord: { name: 'CInputRecord', template: '<div class="picker" />' },
        MultiSelect: { name: 'MultiSelect', template: '<div class="multi" />' },
        Button: {
          name: 'Button',
          props: ['disabled'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')" />',
        },
      },
    },
  })
}

const addButton = (w: ReturnType<typeof mountEditor>) =>
  w.find('[data-test-id="record-editor-add"]')

describe('CFieldRecordEditor adding a related record', () => {
  it('offers no add button unless asked to', () => {
    expect(addButton(mountEditor({ field: field() })).exists()).toBe(false)
  })

  it('offers an add button beside the picker and asks the host for a record', async () => {
    const w = mountEditor({ field: field(), canAddRecord: true })
    expect(w.find('.picker').exists()).toBe(true)

    await addButton(w).trigger('click')
    expect(w.emitted('add-record')).toHaveLength(1)
  })

  it('offers it beside the multi-select of a multiple-select field', () => {
    const w = mountEditor({
      field: field({ isMulti: true, options: { moduleID: 'M2', selectType: 'multiple' } }),
      modelValue: [],
      canAddRecord: true,
    })
    expect(w.find('.multi').exists()).toBe(true)
    expect(addButton(w).exists()).toBe(true)
  })

  it('disables the add button with the editor', () => {
    const w = mountEditor({ field: field(), canAddRecord: true, disabled: true })
    expect(addButton(w).attributes('disabled')).toBeDefined()
  })
})

describe('CFieldRecordEditor listing a multiple-select field', () => {
  it('sends the prefilter, evaluated against the record, as the query', async () => {
    const recordListCancellable = vi.fn(() => ({
      response: () => Promise.resolve({ set: [] }),
      cancel: () => {},
    }))
    mountEditor(
      {
        field: field({
          isMulti: true,
          options: {
            moduleID: 'M2',
            labelField: 'Name',
            selectType: 'multiple',
            prefilter: 'AccountId = ${record.values.AccountId}',
          },
        }),
        namespace: { namespaceID: 'N1' },
        modelValue: [],
      },
      {
        $ComposeAPI: { recordListCancellable },
        $recordContext: ref({ recordID: '0', values: { AccountId: '42' } }),
      },
    )
    await flushPromises()

    expect(recordListCancellable).toHaveBeenCalledWith(
      expect.objectContaining({ query: '(AccountId = 42)' }),
    )
    expect(recordListCancellable.mock.calls[0][0]).not.toHaveProperty('filter')
  })
})
