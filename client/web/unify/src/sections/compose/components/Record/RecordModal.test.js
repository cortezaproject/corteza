import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'

// The modal is open exactly while the URL names a record. Closing it asks the
// router to drop the record; a guard that refuses — unsaved edits kept — must
// leave the modal open, so the dialog never hides itself ahead of the URL.

const route = reactive({ query: {}, params: {} })
const router = { push: vi.fn(() => Promise.resolve()) }

vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => router }))
vi.mock('@/sections/compose/lib/record-modal', () => ({
  usePageEditFlag: () => ({ value: false }),
}))
vi.mock('@/sections/compose/views/Pages/RecordView.vue', () => ({
  default: { name: 'RecordView', template: '<div class="record-view" />' },
}))

import RecordModal from './RecordModal.vue'

const DialogStub = {
  name: 'CDialog',
  props: ['visible'],
  emits: ['update:visible'],
  template: '<div v-if="visible"><slot /></div>',
}

function mountModal() {
  return mount(RecordModal, {
    props: { namespace: { namespaceID: 'N1', slug: 'ns' } },
    global: {
      stubs: { CDialog: DialogStub, Button: true },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
    },
  })
}

beforeEach(() => {
  router.push.mockClear()
  route.query = { recordPageID: 'P1', recordID: 'R1' }
})

describe('RecordModal closing', () => {
  it('asks the router to drop the record when the dialog is dismissed', async () => {
    const w = mountModal()
    await w.findComponent(DialogStub).vm.$emit('update:visible', false)

    expect(router.push).toHaveBeenCalledWith({ query: {} })
  })

  it('stays open while the URL still names the record, as after a refused close', async () => {
    const w = mountModal()
    await w.findComponent(DialogStub).vm.$emit('update:visible', false)
    await nextTick()

    expect(w.findComponent(DialogStub).props('visible')).toBe(true)
    expect(w.find('.record-view').exists()).toBe(true)
  })

  it('closes once the URL drops the record', async () => {
    const w = mountModal()
    route.query = {}
    await nextTick()

    expect(w.findComponent(DialogStub).props('visible')).toBe(false)
  })
})
