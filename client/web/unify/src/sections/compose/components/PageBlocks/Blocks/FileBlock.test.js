import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

import FileBlock from './FileBlock.vue'

const STORED = {
  A1: {
    attachmentID: 'A1',
    name: 'logo.png',
    url: '/a/1',
    previewUrl: '/a/1/preview.jpg',
    meta: { original: { mimetype: 'image/png', size: 900, image: { width: 640, height: 480 } } },
  },
  A2: {
    attachmentID: 'A2',
    name: 'Annual report for the board of directors, final version.pdf',
    url: '/a/2',
    meta: { original: { mimetype: 'application/pdf', size: 2000 } },
  },
  A3: {
    attachmentID: 'A3',
    name: 'Supplier quote Q4.xlsx',
    url: '/a/3',
    meta: { original: { mimetype: 'application/vnd.ms-excel', size: 4000 } },
  },
  A4: {
    attachmentID: 'A4',
    name: 'plan.png',
    url: '/a/4',
    previewUrl: '/a/4/preview.jpg',
    meta: { original: { mimetype: 'image/png', size: 900 } },
  },
}

// Attachments as the block stores them: IDs it resolves through the API.
function mountStored(options) {
  return mount(FileBlock, {
    props: { block: { options }, namespace: { namespaceID: 'N1' } },
    global: {
      plugins: [
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
      ],
      stubs: { CLoadingState: true, CDialog: true },
      provide: {
        $ComposeAPI: {
          baseURL: 'https://api.test',
          attachmentRead: ({ attachmentID }) => Promise.resolve(STORED[attachmentID]),
        },
      },
    },
  })
}

const rows = w => w.findAll('[data-file-list] > li')

describe('FileBlock list', () => {
  // TL;DR: a list is messaging's file list: every file a row with its whole
  // name and its type and size, a picture with its small copy in the tile.
  // Example: logo.png, a PDF and a sheet are three rows; the PDF reads "PDF · 2 kB".
  it('draws every file as a row of the file list', async () => {
    const w = mountStored({ mode: 'list', attachments: ['A1', 'A2', 'A3'] })
    await flushPromises()

    expect(rows(w)).toHaveLength(3)
    expect(rows(w)[1].text()).toContain(STORED.A2.name)
    expect(rows(w)[1].text()).toContain('PDF · 2 kB')
    expect(rows(w)[0].find('img').attributes('src')).toBe('https://api.test/a/1/preview.jpg')
    expect(w.html()).not.toContain('truncate')
  })

  // TL;DR: the list spans the block's width rather than its longest name.
  it("spans the block's width", async () => {
    const w = mountStored({ mode: 'list', attachments: ['A2'] })
    await flushPromises()

    expect(w.find('[data-file-list]').classes()).toContain('file-list-fill')
  })

  // TL;DR: names are shown in a list even when gallery names are hidden.
  it('shows file names in list mode even when gallery names are hidden', async () => {
    const w = mountStored({ mode: 'list', hideFileName: true, attachments: ['A2'] })
    await flushPromises()

    expect(w.text()).toContain(STORED.A2.name)
  })

  // TL;DR: with click to view on, a picture or PDF opens in the viewer from
  // its name, never a bare browser tab; other files only download.
  // Example: the PDF's name is a button that opens the viewer; the sheet's is plain.
  it('opens a picture or PDF in the viewer when click to view is on', async () => {
    const w = mountStored({ mode: 'list', clickToView: true, attachments: ['A2', 'A3'] })
    await flushPromises()

    const open = rows(w)[0].find('[data-testid="attachment-open"]')
    expect(open.element.tagName).toBe('BUTTON')
    expect(rows(w)[1].find('[data-testid="attachment-open"]').exists()).toBe(false)
    expect(w.findAll('a').some(a => a.attributes('target') === '_blank')).toBe(false)

    await open.trigger('click')
    expect(w.findComponent({ name: 'CFileViewer' }).props('file')?.attachmentID).toBe('A2')
  })

  // TL;DR: with click to view off, no file opens.
  it('opens nothing when click to view is off', async () => {
    const w = mountStored({ mode: 'list', clickToView: false, attachments: ['A1', 'A2'] })
    await flushPromises()

    expect(w.find('[data-testid="attachment-open"]').exists()).toBe(false)
  })

  // TL;DR: each row offers a download unless downloads are off.
  it('offers a download per file unless it is turned off', async () => {
    const on = mountStored({ mode: 'list', attachments: ['A2', 'A3'] })
    await flushPromises()
    expect(on.findAll('[data-testid="attachment-download"]')).toHaveLength(2)

    const off = mountStored({ mode: 'list', enableDownload: false, attachments: ['A2', 'A3'] })
    await flushPromises()
    expect(off.find('[data-testid="attachment-download"]').exists()).toBe(false)
  })
})

describe('FileBlock gallery', () => {
  // TL;DR: a gallery is messaging's pictures: a lone picture in its own shape
  // inside 320 × 240, other files as the list beneath.
  // Example: a 640 × 480 logo is a 320 × 240 tile; the PDF is a row under it.
  it('draws pictures as messaging does and other files beneath', async () => {
    const w = mountStored({ mode: 'gallery', attachments: ['A1', 'A2'] })
    await flushPromises()

    const pics = w.findAll('[data-testid="attachment-picture"]')
    expect(pics).toHaveLength(1)
    expect(pics[0].attributes('style')).toContain('width: 320px')
    expect(pics[0].attributes('style')).toContain('height: 240px')
    expect(rows(w)).toHaveLength(1)
    expect(rows(w)[0].text()).toContain(STORED.A2.name)
  })

  // TL;DR: several pictures are squares sharing each row of the block's
  // width; sizes and colours stored by older settings are not applied.
  // Example: two pictures with a stored 500px width and red background are
  // two squares of a growing grid with neither.
  it('spreads several pictures over the block, ignoring stored sizes', async () => {
    const w = mountStored({
      mode: 'gallery',
      width: '500px',
      backgroundColor: '#FF0000',
      attachments: ['A1', 'A4'],
    })
    await flushPromises()

    const pics = w.findAll('[data-testid="attachment-picture"]')
    expect(pics).toHaveLength(2)
    for (const p of pics)
      expect(p.classes()).toEqual(expect.arrayContaining(['aspect-square', 'w-full']))
    expect(pics[0].element.parentElement.classList).toContain('attachment-fill')
    expect(w.html()).not.toContain('500px')
    expect(w.html()).not.toContain('rgb(255, 0, 0)')
  })
})
