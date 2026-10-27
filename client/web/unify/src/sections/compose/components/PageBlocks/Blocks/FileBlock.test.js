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

const STORED = {
  A1: {
    attachmentID: 'A1',
    name: 'logo.png',
    url: '/a/1',
    meta: { original: { mimetype: 'image/png' } },
  },
  A2: {
    attachmentID: 'A2',
    name: 'Annual report for the board of directors, final version.pdf',
    url: '/a/2',
    meta: { original: { mimetype: 'application/pdf', size: 2000 } },
  },
}

// Attachments as the block stores them: IDs it resolves through the API.
function mountStored(options) {
  return mount(FileBlock, {
    props: { block: { options }, namespace: { namespaceID: 'N1' } },
    global: {
      stubs: { ProgressSpinner: true, Button: true },
      provide: {
        $ComposeAPI: {
          baseURL: 'https://api.test',
          attachmentRead: ({ attachmentID }) => Promise.resolve(STORED[attachmentID]),
        },
      },
    },
  })
}

describe('FileBlock list', () => {
  it('shows file names in list mode even when gallery names are hidden', async () => {
    const w = mountStored({ mode: 'list', hideFileName: true, attachments: ['A2'] })
    await flushPromises()

    expect(w.text()).toContain(STORED.A2.name)
  })

  it('opens a file from its name when click to view is on', async () => {
    const w = mountStored({ mode: 'list', clickToView: true, attachments: ['A2'] })
    await flushPromises()

    const link = w.findAll('a').find(a => a.text() === STORED.A2.name)
    expect(link?.attributes('href')).toBe('https://api.test/a/2')
    expect(link?.attributes('target')).toBe('_blank')
  })

  it('leaves the name plain when click to view is off', async () => {
    const w = mountStored({ mode: 'list', clickToView: false, attachments: ['A2'] })
    await flushPromises()

    expect(w.findAll('a').some(a => a.text() === STORED.A2.name)).toBe(false)
  })

  it('wraps a long file name rather than cutting it', async () => {
    const w = mountStored({ mode: 'list', attachments: ['A2'] })
    await flushPromises()

    const html = w.html()
    expect(html).not.toContain('truncate')
    expect(html).toContain('break-words')
  })
})

describe('FileBlock gallery names and files', () => {
  it('hides names in gallery mode when asked', async () => {
    const w = mountStored({ mode: 'gallery', hideFileName: true, attachments: ['A2'] })
    await flushPromises()

    expect(w.text()).not.toContain(STORED.A2.name)
  })

  it('opens a file that has no image preview from its icon', async () => {
    const w = mountStored({
      mode: 'gallery',
      hideFileName: true,
      clickToView: true,
      attachments: ['A2'],
    })
    await flushPromises()

    const link = w.findAll('a').find(a => a.find('.pi-file').exists())
    expect(link?.attributes('href')).toBe('https://api.test/a/2')
  })

  it('wraps gallery names without clamping them', async () => {
    const w = mountStored({ mode: 'gallery', attachments: ['A2'] })
    await flushPromises()

    expect(w.html()).not.toContain('filename-container')
    expect(w.html()).toContain('break-words')
  })
})
