import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import CConversationList from './CConversationList.vue'

const labels = {
  newChat: 'New chat',
  close: 'Close',
  empty: 'None',
  today: 'Today',
  yesterday: 'Yesterday',
  earlier: 'Earlier',
  working: 'Working',
  newReply: 'New reply',
  failed: 'Failed',
  delete: 'Delete',
  deleteConfirm: 'Delete it?',
  moreActions: 'More actions',
}

const items = [{ key: 'k1', label: 'Hello', conversationID: '9', time: new Date().toISOString() }]

function mountList(props = {}) {
  return mount(CConversationList, {
    props: { items, labels, ...props },
    global: {
      plugins: [[PrimeVue, { unstyled: true }], ConfirmationService],
      directives: { tooltip: {} },
    },
  })
}

const actions = (w: ReturnType<typeof mount>) => w.find('[data-testid="agent-list-actions"]')

describe('CConversationList row menu', () => {
  it('offers a saved conversation its menu', () => {
    expect(actions(mountList()).exists()).toBe(true)
  })

  it('offers none when the list is not deletable', () => {
    const w = mountList({ deletable: false })
    expect(w.text()).toContain('Hello')
    expect(actions(w).exists()).toBe(false)
  })
})
