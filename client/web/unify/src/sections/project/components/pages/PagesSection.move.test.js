import {
  createMockComposeAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import PagesSection from './PagesSection.vue'

// Build › Pages moves a page by dragging it, as Compose's page tree does:
// only on the draft and for whoever may reorder the namespace's pages; a
// re-parent resends the whole page as stored, then the level is reordered;
// a failed save says so and shows the server's tree again.

const NS = '900'
const project = { projectID: '11', rootProjectID: '10', config: { namespaceID: NS } }

const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: NS,
  title,
  handle: `h${pageID}`,
  description: `about ${title}`,
  selfID: '0',
  moduleID: '0',
  weight: Number(pageID),
  visible: true,
  labels: { a: 'b' },
  blocks: [{ blockID: '1', kind: 'Content', xywh: [0, 0, 24, 20] }],
  config: { buttons: { submit: { enabled: true } } },
  meta: { notes: 'kept' },
  updatedAt: `2026-10-0${pageID.slice(-1)}T10:00:00Z`,
  ...extra,
})

// Rows 40px tall, 10px apart, in document order (jsdom lays out nothing)
const layout = {}
const rect = (top, left, height = 40, width = 200) => ({
  top,
  bottom: top + height,
  left,
  right: left + width,
  width,
  height,
  x: left,
  y: top,
})

let api, toastHandler, toastErrorHandler, w, realRect

beforeEach(() => {
  realRect = Element.prototype.getBoundingClientRect
  Element.prototype.getBoundingClientRect = function () {
    const at = this.dataset?.key && layout[this.dataset.key]
    return at ? rect(at.top, at.left) : rect(0, 0, 400, 600)
  }
  Object.assign(layout, {
    101: { top: 0, left: 0 },
    102: { top: 50, left: 0 },
    103: { top: 100, left: 0 },
  })
  api = createMockComposeAPI({
    pageList: vi
      .fn()
      .mockResolvedValue({ set: [page('101', 'One'), page('102', 'Two'), page('103', 'Three')] }),
    namespaceRead: vi.fn().mockResolvedValue({ namespaceID: NS, canCreatePage: true }),
    pageRead: vi.fn(async ({ pageID }) => page(pageID, `Fresh ${pageID}`)),
    pageUpdate: vi.fn(async p => p),
    pageReorder: vi.fn().mockResolvedValue({}),
  })
  createTestPinia({ $ComposeAPI: api })
  toastHandler = vi.fn()
  toastErrorHandler = vi.fn(() => toastHandler)
})

afterEach(() => {
  Element.prototype.getBoundingClientRect = realRect
  w?.unmount()
  w = null
})

async function mountSection(editable = true) {
  w = mountWithContext(
    PagesSection,
    {
      composeAPI: api,
      additionalProvides: { $toast: { toastErrorHandler } },
    },
    {
      props: { project, editable },
      global: {
        stubs: {
          Tag: true,
          Button: true,
          Menu: true,
          ProgressSpinner: true,
          CompanionBanner: true,
          CompanionLauncher: true,
        },
        directives: { tooltip: {} },
      },
      attachTo: document.body,
    },
  )
  await flushPromises()
  return w
}

const tid = id => `[data-test-id="${id}"]`
const grips = () => w.findAll('.page-grip').length
const titles = () => w.findAll(tid('page-tree-title')).map(e => e.text())
const event = (type, x, y) =>
  new MouseEvent(type, { bubbles: true, clientX: x, clientY: y, button: 0 })
async function dragTo(key, x, y) {
  w.find(`[data-key="${key}"] .page-grip`).element.dispatchEvent(event('pointerdown', 10, 110))
  document.dispatchEvent(event('pointermove', x, y))
  await flushPromises()
  document.dispatchEvent(event('pointerup', x, y))
  await flushPromises()
}

describe('Build › Pages: moving a page', () => {
  it('gives every page a grip on the draft, for whoever may reorder the pages', async () => {
    await mountSection()
    expect(api.namespaceRead).toHaveBeenCalledWith({ namespaceID: NS })
    expect(grips()).toBe(3)
    expect(w.find(tid('pg-tree-hint')).text()).toBe('project.console.pages.treeHintDrag')
  })

  it('offers no grip on a version that is not the draft', async () => {
    await mountSection(false)
    expect(titles()).toEqual(['One', 'Two', 'Three'])
    expect(grips()).toBe(0)
    expect(w.find(tid('pg-tree-hint')).text()).toBe('project.console.pages.treeHint')
  })

  it('offers no grip without page-create on the namespace, or when it cannot be read', async () => {
    api.namespaceRead.mockResolvedValueOnce({ namespaceID: NS, canCreatePage: false })
    await mountSection()
    expect(grips()).toBe(0)
    w.unmount()

    api.namespaceRead.mockRejectedValueOnce(new Error('nope'))
    await mountSection()
    expect(titles()).toEqual(['One', 'Two', 'Three'])
    expect(grips()).toBe(0)
  })

  it('reorders a level with one reorder call, then reads the pages again', async () => {
    await mountSection()
    api.pageList.mockClear()
    await dragTo('103', 10, -5)

    expect(api.pageRead).not.toHaveBeenCalled()
    expect(api.pageUpdate).not.toHaveBeenCalled()
    expect(api.pageReorder).toHaveBeenCalledWith({
      namespaceID: NS,
      selfID: '0',
      pageIDs: ['103', '101', '102'],
    })
    expect(api.pageList).toHaveBeenCalledTimes(1)
  })

  it('re-parents by resending the whole page as stored, then orders its new level', async () => {
    await mountSection()
    await dragTo('103', 10, 20)

    expect(api.pageRead).toHaveBeenCalledWith({ namespaceID: NS, pageID: '103' })
    const fresh = page('103', 'Fresh 103')
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.pageUpdate.mock.calls[0][0]).toEqual({
      namespaceID: NS,
      pageID: '103',
      selfID: '101',
      title: fresh.title,
      handle: fresh.handle,
      description: fresh.description,
      weight: fresh.weight,
      labels: fresh.labels,
      visible: true,
      blocks: fresh.blocks,
      config: fresh.config,
      meta: fresh.meta,
      updatedAt: fresh.updatedAt,
    })
    expect(api.pageReorder).toHaveBeenCalledWith({
      namespaceID: NS,
      selfID: '101',
      pageIDs: ['103'],
    })
    expect(api.pageUpdate.mock.invocationCallOrder[0]).toBeLessThan(
      api.pageReorder.mock.invocationCallOrder[0],
    )
  })

  it('shows the moved tree once the pages are read back', async () => {
    await mountSection()
    api.pageList.mockResolvedValueOnce({
      set: [
        page('103', 'Three', { weight: 1 }),
        page('101', 'One', { weight: 2 }),
        page('102', 'Two', { weight: 3 }),
      ],
    })
    await dragTo('103', 10, -5)
    expect(titles()).toEqual(['Three', 'One', 'Two'])
  })

  it('says a failed move failed and shows the server’s tree again', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await mountSection()
    const err = new Error('denied')
    api.pageReorder.mockRejectedValueOnce(err)
    api.pageList.mockClear()
    await dragTo('103', 10, -5)

    expect(toastErrorHandler).toHaveBeenCalledWith('page.pageMoveFailed')
    expect(toastHandler).toHaveBeenCalledWith(err)
    expect(api.pageList).toHaveBeenCalledTimes(1)
    expect(titles()).toEqual(['One', 'Two', 'Three'])
    expect(w.find(tid('page-carry')).exists()).toBe(false)
  })
})
