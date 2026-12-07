import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CMessagingAttachments from './CMessagingAttachments.vue'
import CDialog from '../dialog/CDialog.vue'
import { useChatStore } from '../../stores/useChatStore'

const render = (attachments: any[]) => {
  setActivePinia(createPinia())
  return mount(CMessagingAttachments, { props: { roomID: '1', attachments } })
}

describe('CMessagingAttachments', () => {
  // TL;DR: a file an administrator deleted keeps its name in the message,
  // says it was removed, and offers nothing to open or download.
  // Example: a message carries a report Cene deleted and a plan still there;
  // the report reads "Removed by an administrator" with no download, the
  // plan keeps its download.
  it('names a removed file and offers nothing for it', () => {
    const w = render([
      {
        attachmentID: '1',
        name: 'report.pdf',
        size: 2048,
        mimetype: 'application/pdf',
        removed: true,
      },
      { attachmentID: '2', name: 'plan.txt', size: 12, mimetype: 'text/plain' },
    ])
    const files = w.findAll('[data-testid="messaging-attachment-file"]')
    expect(files).toHaveLength(2)

    const removed = files[0]
    expect(removed.find('[data-testid="messaging-attachment-removed"]').text()).toContain(
      'report.pdf',
    )
    expect(removed.text()).toContain('messaging.files.removed')
    expect(removed.find('[data-testid="messaging-attachment-download"]').exists()).toBe(false)
    expect(removed.find('[data-testid="messaging-attachment-open"]').exists()).toBe(false)

    const kept = files[1]
    expect(kept.find('[data-testid="messaging-attachment-removed"]').exists()).toBe(false)
    expect(kept.find('[data-testid="messaging-attachment-download"]').exists()).toBe(true)
  })

  describe('a picture opened from the message', () => {
    const screen = { w: window.innerWidth, h: window.innerHeight }
    beforeEach(() => {
      Object.assign(window, { innerWidth: 1440, innerHeight: 900 })
    })
    afterEach(() => {
      Object.assign(window, { innerWidth: screen.w, innerHeight: screen.h })
    })

    const picture = (width: number, height: number) => ({
      attachmentID: '7',
      name: 'shot.png',
      size: 1000,
      mimetype: 'image/png',
      preview: true,
      width,
      height,
    })

    const openPicture = async (width: number, height: number) => {
      setActivePinia(createPinia())
      vi.spyOn(useChatStore(), 'fileURL').mockResolvedValue('blob:shot')
      const w = mount(CMessagingAttachments, {
        props: { roomID: '1', attachments: [picture(width, height)] },
        attachTo: document.body,
      })
      await w.find('[data-testid="messaging-attachment-picture"]').trigger('click')
      await flushPromises()
      const q = (sel: string) => document.body.querySelector(sel) as HTMLElement | null
      return { w, q }
    }

    // TL;DR: a picture larger than the screen opens fitted to 95% of it,
    // keeping its shape, in a dialog as wide as the picture.
    // Example: a 1440 × 1000 screenshot on a 1440 × 900 window opens at
    // 1228 × 853, where the old dialog showed it at about 810 × 560.
    it('fits a picture larger than the screen to it', async () => {
      const { w, q } = await openPicture(1440, 1000)
      expect(w.findComponent(CDialog).props('size')).toBe('fit')
      const view = q('[data-testid="messaging-attachment-view"]')!
      expect(view.style.width).toBe('1228px')
      expect(view.style.height).toBe('853px')
      expect(view.dataset.actual).toBe('false')
    })

    // TL;DR: a picture that fits is shown at its own size, never enlarged,
    // and a click on it does not switch to 100%.
    // Example: a 400 × 300 picture opens at 400 × 300; clicking it does nothing.
    it('shows a smaller picture at its own size with no switch', async () => {
      const { q } = await openPicture(400, 300)
      const view = q('[data-testid="messaging-attachment-view"]')!
      expect(view.style.width).toBe('400px')
      expect(view.style.height).toBe('300px')
      view.click()
      await flushPromises()
      expect(view.dataset.actual).toBe('false')
    })

    // TL;DR: a larger picture switches to 100% inside the same box by a
    // click on it, and back to fitted by another.
    // Example: the 1440 × 1000 screenshot, clicked, is drawn 1440 px wide in
    // its 1228 × 853 box; a second click puts it back.
    it('switches a larger picture to 100% and back', async () => {
      const { q } = await openPicture(1440, 1000)
      const view = q('[data-testid="messaging-attachment-view"]')!
      view.click()
      await flushPromises()
      expect(view.dataset.actual).toBe('true')
      expect(view.style.width).toBe('1228px')
      expect(view.querySelector('img')!.style.width).toBe('1440px')
      view.click()
      await flushPromises()
      expect(view.dataset.actual).toBe('false')
      expect(view.querySelector('img')!.style.width).toBe('100%')
    })

    // TL;DR: every opened picture, larger than the screen or not, offers
    // Open in new tab: a link to the picture itself in a tab of its own.
    // Example: a 400 × 300 picture and a 1440 × 1000 screenshot both show the
    // link, pointing at the picture's own address, opening in a new tab.
    it('offers every picture in a tab of its own', async () => {
      for (const [w, h] of [
        [400, 300],
        [1440, 1000],
      ]) {
        const { w: wrapper, q } = await openPicture(w, h)
        const link = q('[data-testid="messaging-attachment-new-tab"]') as HTMLAnchorElement
        expect(link.tagName).toBe('A')
        expect(link.getAttribute('href')).toBe('blob:shot')
        expect(link.target).toBe('_blank')
        expect(link.rel).toBe('noopener')
        expect(link.textContent).toContain('messaging.files.openInNewTab')
        wrapper.unmount()
      }
    })
  })

  // TL;DR: a PDF opened from its row offers Open in new tab too, a link to
  // the PDF itself for the browser's own viewer in a tab of its own.
  // Example: notes.pdf, opened, shows the link to its address beside Download.
  it('offers an opened PDF in a tab of its own', async () => {
    setActivePinia(createPinia())
    vi.spyOn(useChatStore(), 'fileURL').mockResolvedValue('blob:notes')
    const w = mount(CMessagingAttachments, {
      props: {
        roomID: '1',
        attachments: [
          { attachmentID: '9', name: 'notes.pdf', size: 2048, mimetype: 'application/pdf' },
        ],
      },
      attachTo: document.body,
    })
    await w.find('[data-testid="messaging-attachment-open"]').trigger('click')
    await flushPromises()
    const link = document.body.querySelector(
      '[data-testid="messaging-attachment-new-tab"]',
    ) as HTMLAnchorElement
    expect(link.getAttribute('href')).toBe('blob:notes')
    expect(link.target).toBe('_blank')
    expect(document.body.querySelector('[data-testid="messaging-attachment-pdf"]')).not.toBeNull()
    w.unmount()
  })
})
