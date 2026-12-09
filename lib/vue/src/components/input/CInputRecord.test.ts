import { afterEach, describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import CInputRecord from './CInputRecord.vue'

vi.mock('../../stores/useModuleStore', () => ({
  useModuleStore: () => ({ getByID: () => null }),
}))
vi.mock('../../stores/useRecordStore', () => ({
  useRecordStore: () => ({ getByID: () => null, resolveRecordLabels: () => {} }),
}))

const contacts = [
  { recordID: '1', values: [{ name: 'Name', value: 'John Doe' }] },
  { recordID: '2', values: [{ name: 'Name', value: 'Jane Doe' }] },
]

function mountPicker(props: Record<string, unknown> = {}) {
  const recordList = vi.fn(() => Promise.resolve({ set: contacts }))
  const wrapper = mount(CInputRecord, {
    props: { namespaceID: 'N1', moduleID: 'M2', labelField: 'Name', ...props },
    global: {
      provide: {
        $ComposeAPI: { recordList },
        $recordContext: ref({ recordID: '0', values: { AccountId: '42' } }),
      },
      stubs: {
        Select: {
          name: 'Select',
          props: ['options'],
          emits: ['filter', 'show'],
          template: '<ul><li v-for="o in options" :key="o.recordID">{{ o.label }}</li></ul>',
        },
        Button: true,
      },
    },
  })
  return { wrapper, recordList }
}

const sentQuery = (recordList: ReturnType<typeof vi.fn>) =>
  recordList.mock.calls[recordList.mock.calls.length - 1][0]

afterEach(() => vi.useRealTimers())

describe('CInputRecord listing its options', () => {
  it('sends the prefilter, evaluated against the record, as the query', async () => {
    const { wrapper, recordList } = mountPicker({
      prefilter: 'AccountId = ${record.values.AccountId}',
    })
    await flushPromises()

    expect(sentQuery(recordList)).toMatchObject({ query: '(AccountId = 42)' })
    expect(sentQuery(recordList)).not.toHaveProperty('filter')
    expect(wrapper.findAll('li').map(li => li.text())).toEqual(['John Doe', 'Jane Doe'])
  })

  it('searches the label field on the server when no query fields are picked', async () => {
    vi.useFakeTimers()
    const { wrapper, recordList } = mountPicker()
    await flushPromises()

    wrapper.findComponent({ name: 'Select' }).vm.$emit('filter', { value: 'Max' })
    vi.advanceTimersByTime(300)
    await flushPromises()

    expect(sentQuery(recordList)).toMatchObject({ query: "(Name LIKE '%Max%')" })
  })

  it('searches the picked query fields within the prefilter', async () => {
    vi.useFakeTimers()
    const { wrapper, recordList } = mountPicker({
      prefilter: 'AccountId = ${record.values.AccountId}',
      queryFields: ['Name', 'Email'],
    })
    await flushPromises()

    wrapper.findComponent({ name: 'Select' }).vm.$emit('filter', { value: 'Max' })
    vi.advanceTimersByTime(300)
    await flushPromises()

    expect(sentQuery(recordList)).toMatchObject({
      query: "(AccountId = 42) AND (Name LIKE '%Max%' OR Email LIKE '%Max%')",
    })
  })
})
