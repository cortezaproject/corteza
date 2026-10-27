import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

import FileBlock from './FileBlock.vue'

const image = {
  attachmentID: 'A1',
  name: 'logo.png',
  url: '/logo.png',
  meta: { original: { mimetype: 'image/png' } },
}

function mountBlock(options) {
  return mount(FileBlock, {
    props: { block: { options }, namespace: { namespaceID: 'N1' } },
    global: {
      stubs: { ProgressSpinner: true },
      provide: { $ComposeAPI: {} },
    },
  })
}

describe('FileBlock gallery', () => {
  it('paints the background colour the picker stored', async () => {
    // The colour picker stores a full CSS hex, leading # included.
    const w = mountBlock({ mode: 'gallery', backgroundColor: '#FF0000', attachments: [image] })
    await flushPromises()

    expect(w.get('img').element.style.backgroundColor).toBe('rgb(255, 0, 0)')
  })
})
