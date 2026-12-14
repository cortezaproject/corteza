import { describe, expect, it, vi } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CFileList from './CFileList.vue'
import { fileLook } from '../../utils/files'

const files = [
  { key: 1, name: 'Support Portal_Developer Requirements & User Journeys.pdf', size: 961000 },
  { key: 2, name: 'notes', mimetype: 'application/octet-stream', size: 820 },
]

describe('CFileList', () => {
  // TL;DR: each file is one row: its family's soft tile, its whole name in
  // medium weight, its type and size beneath.
  // Example: a long PDF name is shown whole over "PDF · 961 kB".
  it('names each file whole, with its type and size', () => {
    const w = mount(CFileList, { props: { files, unknownType: 'File' } })
    const rows = w.findAll('[data-file-list] > li')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain(files[0].name)
    expect(rows[0].find('[data-entity-part="subtitle"]').text()).toBe('PDF · 961 kB')
    expect(rows[1].find('[data-entity-part="subtitle"]').text()).toBe('File · 820 B')
    expect(w.html()).not.toContain('truncate')
    for (const r of rows)
      expect(r.find('[data-entity-part="title"] > *').classes()).toContain('font-medium')
  })

  // TL;DR: a file's family picks the tile: PDF red, documents blue, sheets
  // green, slides orange, archives amber; anything else is the attachment kind.
  // Example: report.pdf is red, data.csv green, build.zip amber, a nameless blob a paperclip.
  it('draws each family with its own glyph and hue', () => {
    expect(fileLook('report.pdf')).toEqual({ icon: 'pi pi-file-pdf', hue: 'red' })
    expect(fileLook('brief.DOCX').hue).toBe('blue')
    expect(fileLook('data.csv').hue).toBe('green')
    expect(fileLook('deck.pptx').hue).toBe('orange')
    expect(fileLook('build.zip').hue).toBe('amber')
    expect(fileLook('scan', 'application/pdf').hue).toBe('red')
    expect(fileLook('photo.jpg').icon).toBe('pi pi-image')
    expect(fileLook('blob', 'application/octet-stream')).toEqual({
      icon: 'pi pi-paperclip',
      hue: 'gray',
    })
    const tile = mount(CFileList, { props: { files: [files[0]] } }).find('[data-icon-tile]')
    expect(tile.classes().join(' ')).toContain('red')
  })

  // TL;DR: a name the place lets open is a button that says which file; one
  // with an address is a link to it in a tab of its own; others are text.
  it('opens a file by its name when the place allows it', async () => {
    const w = mount(CFileList, {
      props: {
        files,
        openable: (f: any) => f.key === 1,
        hrefOf: (f: any) => (f.key === 2 ? '/f/2' : ''),
      },
    })
    const button = w.find('button.file-open')
    expect(button.text()).toBe(files[0].name)
    await button.trigger('click')
    expect(w.emitted('open')?.[0]?.[0]).toMatchObject({ key: 1 })
    const link = w.find('a.file-open')
    expect(link.attributes('href')).toBe('/f/2')
    expect(link.attributes('target')).toBe('_blank')
    expect(button.classes()).toContain('font-medium')
    expect(link.classes()).toContain('font-medium')
  })

  // TL;DR: the place puts its own actions at a row's end, and may add to the
  // caption; a picture given a thumbnail shows itself in the tile.
  it('takes the place’s actions, caption and thumbnail', () => {
    const w = mount(CFileList, {
      props: { files: [{ ...files[0], thumbnail: 'blob:pic' }] },
      slots: {
        actions: ({ file }: any) => h('button', { 'data-testid': 'act' }, `x ${file.key}`),
        caption: ({ text }: any) => `${text} · pending`,
      },
    })
    expect(w.find('[data-testid="act"]').text()).toBe('x 1')
    expect(w.find('[data-entity-part="subtitle"]').text()).toBe('PDF · 961 kB · pending')
    expect(w.find('[data-icon-tile] img').attributes('src')).toBe('blob:pic')
  })

  // TL;DR: a click anywhere on a row that opens opens it, as its name would;
  // a click on the row's actions does only what the action does.
  // Example: clicking a PDF row's caption previews it, its download button
  // only downloads, and a linked file's row opens the link in a new tab.
  it('opens a file from anywhere on its row, never from its actions', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const w = mount(CFileList, {
      props: {
        files,
        openable: (f: any) => f.key === 1,
        hrefOf: (f: any) => (f.key === 2 ? '/f/2' : ''),
      },
      slots: { actions: () => h('button', { 'data-testid': 'act' }, 'download') },
    })
    const rows = w.findAll('[data-file-list] > li')
    await rows[0].find('[data-entity-part="subtitle"]').trigger('click')
    expect(w.emitted('open')).toHaveLength(1)
    await rows[0].find('[data-testid="act"]').trigger('click')
    expect(w.emitted('open')).toHaveLength(1)
    await rows[1].trigger('click')
    expect(open).toHaveBeenCalledWith('/f/2', '_blank', 'noopener')
    expect(rows[0].classes()).toContain('cursor-pointer')
    open.mockRestore()
  })

  // TL;DR: a file's name is never underlined, not even under the pointer;
  // the row's tint says it opens.
  // Example: an openable PDF's button and a linked file's anchor carry no
  // underline class, hovered or not.
  it('never underlines a file name', () => {
    const w = mount(CFileList, {
      props: {
        files,
        openable: (f: any) => f.key === 1,
        hrefOf: (f: any) => (f.key === 2 ? '/f/2' : ''),
      },
    })
    expect(w.html()).not.toMatch(/underline/)
  })

  // TL;DR: a name wraps between words, never letter by letter, so a list in
  // a table cell is as wide as its longest word.
  it('wraps a name between words only', () => {
    const w = mount(CFileList, {
      props: {
        files,
        openable: (f: any) => f.key === 1,
        hrefOf: (f: any) => (f.key === 2 ? '/f/2' : ''),
      },
    })
    expect(w.html()).not.toContain('anywhere')
    expect(w.findAll('.break-words').length).toBeGreaterThanOrEqual(files.length)
  })

  // TL;DR: a row first drawn without a caption gains one when its file's
  // name or size arrives later.
  // Example: a row named by its ID reads "PDF · 2 kB" once report.pdf loads.
  it('captions a row whose file is known only later', async () => {
    const w = mount(CFileList, { props: { files: [{ key: 1, name: '12345' }] } })
    expect(w.find('[data-entity-part="subtitle"]').exists()).toBe(false)
    await w.setProps({ files: [{ key: 1, name: 'report.pdf', size: 2000 }] })
    expect(w.find('[data-entity-part="subtitle"]').text()).toBe('PDF · 2 kB')
  })
})
