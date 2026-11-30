import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CMessagingAttachments from './CMessagingAttachments.vue'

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
})
