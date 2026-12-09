import { describe, it, expect, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import CPromptComposeRecordPicker from './CPromptComposeRecordPicker.vue'

const vars = (vv: Record<string, [string, unknown]>) =>
  Object.fromEntries(Object.entries(vv).map(([k, [t, val]]) => [k, { '@type': t, '@value': val }]))

async function mountPicker() {
  const recordListCancellable = vi.fn(() => ({
    response: () => Promise.resolve({ filter: {}, set: [] }),
    cancel: () => {},
  }))
  const wrapper = shallowMount(CPromptComposeRecordPicker, {
    props: {
      payload: vars({
        namespace: ['ID', 'N1'],
        module: ['ComposeModule', { moduleID: 'M2', fields: [{ name: 'Name' }] }],
        labelField: ['String', 'Name'],
        prefilter: ['String', "Status = 'open'"],
      }),
    },
    global: {
      mocks: { $ComposeAPI: { recordListCancellable }, $t: (k: string) => k },
    },
  })
  await flushPromises()
  return { wrapper, recordListCancellable }
}

const lastQuery = (fn: ReturnType<typeof vi.fn>) => fn.mock.calls[fn.mock.calls.length - 1][0].query

describe('CPromptComposeRecordPicker query', () => {
  it('lists the prefiltered records first', async () => {
    const { recordListCancellable } = await mountPicker()
    expect(lastQuery(recordListCancellable)).toBe("(Status = 'open')")
  })

  it('searches the label field within the prefilter, escaping quotes the QL way', async () => {
    const { wrapper, recordListCancellable } = await mountPicker()
    ;(wrapper.vm as any).runSearch("O'Br")
    expect(lastQuery(recordListCancellable)).toBe("(Status = 'open') AND (Name LIKE '%O\\'Br%')")
  })

  it('keeps the same search on the next page', async () => {
    const { wrapper, recordListCancellable } = await mountPicker()
    ;(wrapper.vm as any).runSearch('Max')
    ;(wrapper.vm as any).filter.pageCursor = 'next'
    await flushPromises()
    const last = recordListCancellable.mock.calls[recordListCancellable.mock.calls.length - 1][0]
    expect(last).toMatchObject({
      pageCursor: 'next',
      query: "(Status = 'open') AND (Name LIKE '%Max%')",
    })
  })
})
