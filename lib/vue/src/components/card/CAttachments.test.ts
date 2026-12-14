import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CAttachments from './CAttachments.vue'
import CFileViewer from './CFileViewer.vue'

const files = [
  { attachmentID: '1', name: 'wall.png', mimetype: 'image/png', width: 640, height: 480 },
  { attachmentID: '2', name: 'plan.png', mimetype: 'image/png' },
  { attachmentID: '3', name: 'report.pdf', mimetype: 'application/pdf', size: 2000 },
  { attachmentID: '4', name: 'quote.xlsx', size: 4000 },
]

const render = (props: Record<string, unknown> = {}) =>
  mount(CAttachments, {
    props: {
      attachments: files,
      pictureURL: (a: any) => `small:${a.attachmentID}`,
      fileURL: (a: any) => `whole:${a.attachmentID}`,
      ...props,
    },
    global: { stubs: { CDialog: true } },
  })

describe('CAttachments', () => {
  // TL;DR: pictures are drawn as pictures, two to a row, and every other
  // file is a row of the file list beneath.
  // Example: two PNGs are 128px squares; the PDF and the sheet are two rows.
  it('draws pictures as pictures and other files as the list', async () => {
    const w = render()
    await flushPromises()
    const pics = w.findAll('[data-testid="attachment-picture"]')
    expect(pics).toHaveLength(2)
    expect(pics[0].classes()).toEqual(expect.arrayContaining(['h-32', 'w-32']))
    expect(pics[0].find('img').attributes('src')).toBe('small:1')
    const rows = w.findAll('[data-file-list] > li')
    expect(rows.map(r => r.attributes('data-name'))).toEqual(['report.pdf', 'quote.xlsx'])
  })

  // TL;DR: a lone picture keeps its shape inside 320 × 240.
  it('fits a lone picture into 320 × 240 in its own shape', async () => {
    const w = render({ attachments: [files[0]] })
    await flushPromises()
    const style = w.find('[data-testid="attachment-picture"]').attributes('style')
    expect(style).toContain('width: 320px')
    expect(style).toContain('height: 240px')
  })

  // TL;DR: as rows, every file is a row of the list, a picture with its
  // small copy in the tile.
  it('puts pictures in the list, each with its small copy, as rows', async () => {
    const w = render({ rows: true })
    await flushPromises()
    expect(w.find('[data-testid="attachment-picture"]').exists()).toBe(false)
    const rows = w.findAll('[data-file-list] > li')
    expect(rows).toHaveLength(4)
    expect(rows[0].find('img').attributes('src')).toBe('small:1')
  })

  // TL;DR: a picture or PDF opens in the viewer; other files do not open.
  // Example: the PDF's name opens the viewer on it; the sheet's name is text.
  it('opens a picture or PDF in the viewer and nothing else', async () => {
    const w = render()
    await flushPromises()
    const opens = w.findAll('[data-testid="attachment-open"]')
    expect(opens).toHaveLength(1)
    await opens[0].trigger('click')
    expect(w.findComponent(CFileViewer).props('file')).toMatchObject({ attachmentID: '3' })
    await w.findAll('[data-testid="attachment-picture"]')[1].trigger('click')
    expect(w.findComponent(CFileViewer).props('file')).toMatchObject({ attachmentID: '2' })
  })

  // TL;DR: a place that says a file does not open, or offers no download,
  // gets neither.
  it('opens and saves only what the place allows', async () => {
    const w = render({ openable: () => false })
    await flushPromises()
    expect(w.find('[data-testid="attachment-open"]').exists()).toBe(false)
    expect(w.find('[data-testid="attachment-download"]').exists()).toBe(false)
    await w.find('[data-testid="attachment-picture"]').trigger('click')
    expect(w.findComponent(CFileViewer).props('file')).toBeNull()

    const saving = render({ download: () => {} })
    await flushPromises()
    expect(saving.findAll('[data-testid="attachment-download"]')).toHaveLength(2)
  })

  // TL;DR: `fill` spreads the files over their column: the list spans it and
  // several pictures are squares sharing each row; a lone one keeps its shape.
  it('spreads files over the column when told to fill', async () => {
    const w = render({ size: 'fill' })
    await flushPromises()
    const pics = w.findAll('[data-testid="attachment-picture"]')
    expect(pics[0].classes()).toEqual(expect.arrayContaining(['aspect-square', 'w-full']))
    expect(pics[0].element.parentElement!.classList).toContain('attachment-fill')
    expect(w.find('[data-file-list]').classes()).toContain('file-list-fill')

    const lone = render({ size: 'fill', attachments: [files[0]] })
    await flushPromises()
    expect(lone.find('[data-testid="attachment-picture"]').attributes('style')).toContain(
      'width: 320px',
    )
  })

  // TL;DR: `compact` suits a table cell: every picture a 64px square, a lone
  // one too, and a list never narrower than 16 rem.
  it('keeps files small and readable in a table cell when compact', async () => {
    const w = render({ size: 'compact', attachments: [files[0]] })
    await flushPromises()
    const pic = w.find('[data-testid="attachment-picture"]')
    expect(pic.classes()).toEqual(expect.arrayContaining(['h-16', 'w-16']))
    expect(pic.attributes('style')).toBeUndefined()

    const list = render({ size: 'compact', rows: true })
    await flushPromises()
    expect(list.find('[data-file-list]').classes()).toContain('file-list-compact')
  })
})
