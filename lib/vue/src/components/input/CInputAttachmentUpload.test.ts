import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CInputAttachmentUpload from './CInputAttachmentUpload.vue'

const NAMES: Record<string, string> = { '101': 'invoice.pdf', '102': 'logo.png' }

function apiReading(names: Record<string, string>) {
  return {
    attachmentRead: vi.fn(async ({ attachmentID }: { attachmentID: string }) => {
      if (!(attachmentID in names)) throw new Error('attachment not found')
      return { attachmentID, name: names[attachmentID] }
    }),
  }
}

// Reads that stay pending until settle() answers them with the given names.
function deferredReads() {
  const waiting: { id: string; resolve: (v: unknown) => void; reject: (e: Error) => void }[] = []
  const api = {
    attachmentRead: vi.fn(
      ({ attachmentID }: { attachmentID: string }) =>
        new Promise((resolve, reject) => waiting.push({ id: attachmentID, resolve, reject })),
    ),
  }
  const settle = (names: Record<string, string>) => {
    for (const w of waiting.splice(0)) {
      if (w.id in names) w.resolve({ attachmentID: w.id, name: names[w.id] })
      else w.reject(new Error('attachment not found'))
    }
  }
  return { api, settle }
}

async function mountWith(modelValue: string | null, api = apiReading(NAMES)) {
  const wrapper = mount(CInputAttachmentUpload, {
    props: { modelValue },
    global: { provide: { $SystemAPI: api } },
  })
  await flushPromises()
  const labels = () => wrapper.findAll('[data-testid="attachment-upload-name"]').map(s => s.text())
  return { wrapper, api, labels }
}

describe('CInputAttachmentUpload', () => {
  it('shows each saved attachment by its file name, read by id', async () => {
    const { api, labels } = await mountWith('101,102')

    expect(labels()).toEqual(['invoice.pdf', 'logo.png'])
    expect(api.attachmentRead).toHaveBeenCalledWith({ kind: 'automation', attachmentID: '101' })
    expect(api.attachmentRead).toHaveBeenCalledWith({ kind: 'automation', attachmentID: '102' })
  })

  it('keeps the id for an attachment that cannot be read', async () => {
    const { labels } = await mountWith('101,999')

    expect(labels()).toEqual(['invoice.pdf', '999'])
  })

  it('reads the names of ids that arrive after mounting', async () => {
    const { wrapper, labels } = await mountWith(null)
    expect(labels()).toEqual([])

    await wrapper.setProps({ modelValue: '102' })
    await flushPromises()

    expect(labels()).toEqual(['logo.png'])
  })

  it('does not read a name it already knows', async () => {
    const { wrapper, api } = await mountWith('101')
    expect(api.attachmentRead).toHaveBeenCalledTimes(1)

    await wrapper.setProps({ modelValue: '101,102' })
    await flushPromises()

    expect(api.attachmentRead).toHaveBeenCalledTimes(2)
    expect(api.attachmentRead).toHaveBeenLastCalledWith({ kind: 'automation', attachmentID: '102' })
  })

  it('reads all the names at once, not one after another', async () => {
    const reads = deferredReads()
    const { labels } = await mountWith('101,102,103', reads.api)

    expect(reads.api.attachmentRead).toHaveBeenCalledTimes(3)

    reads.settle({ '101': 'invoice.pdf', '102': 'logo.png', '103': 'notes.txt' })
    await flushPromises()
    expect(labels()).toEqual(['invoice.pdf', 'logo.png', 'notes.txt'])
  })

  it('reads each id once when the value changes while names are loading', async () => {
    const reads = deferredReads()
    const { wrapper, labels } = await mountWith('101', reads.api)

    await wrapper.setProps({ modelValue: '101,102' })
    await flushPromises()

    const ids = reads.api.attachmentRead.mock.calls.map(([a]) => a.attachmentID)
    expect(ids).toEqual(['101', '102'])

    reads.settle(NAMES)
    await flushPromises()
    expect(labels()).toEqual(['invoice.pdf', 'logo.png'])
  })

  it('emits nothing while it reads names', async () => {
    const { wrapper } = await mountWith('101,102')

    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('lays out the drop zone and files as a column with even gaps', async () => {
    const { wrapper } = await mountWith('101,102')
    expect(wrapper.classes()).toEqual(expect.arrayContaining(['flex', 'flex-col', 'gap-2']))
    for (const row of wrapper.findAll('[data-file-list] > li')) {
      expect(row.classes()).not.toContain('my-1')
    }
  })
})
