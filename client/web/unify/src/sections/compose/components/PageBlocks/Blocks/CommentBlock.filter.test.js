import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive } from 'vue'
import { compose } from '@planetcrust/human-js'

// A prefilter reading the page record cannot be evaluated where there is no
// record; the block says so rather than reporting that there are no comments.

const mod = new compose.Module({
  moduleID: '5',
  namespaceID: '1',
  canCreateRecord: true,
  fields: [
    { name: 'Content', kind: 'String', canReadRecordValue: true },
    { name: 'Reference', kind: 'Record' },
  ],
})

vi.mock('@planetcrust/human-vue', () => ({
  usePresence: () => {},
  useTyping: () => ({ people: [], typed: () => {}, stopped: () => {} }),
  components: {
    CTypingLine: { template: '<span />' },
    CRichTextInput: { template: '<div />', methods: { clear() {} } },
    CFieldViewer: { template: '<span />' },
  },
  CEmojiPicker: { template: '<div />' },
  loadEmojiData: () => Promise.resolve([]),
  useModuleStore: () => ({ getByID: () => mod }),
  useUserStore: () => ({ findByID: () => null, resolveUsers: () => Promise.resolve() }),
  useRecordStore: () => ({ findByID: () => Promise.resolve(null), getByID: () => null }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const route = reactive({ query: {} })
vi.mock('vue-router', () => ({ useRoute: () => route }))

const CommentBlock = (await import('./CommentBlock.vue')).default

let api

function mountBlock({ record } = {}) {
  return mount(CommentBlock, {
    props: {
      block: {
        kind: 'Comment',
        blockID: '300',
        options: {
          moduleID: '5',
          contentField: 'Content',
          filter: "Reference = '${record.recordID}'",
        },
      },
      namespace: { namespaceID: '1', slug: 'crm' },
      page: { pageID: '200' },
      record,
    },
    global: {
      provide: { $ComposeAPI: api, $toast: {}, $Auth: { user: { userID: '9' } } },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        PageBlock: { template: '<div><slot /></div>' },
        ProgressSpinner: true,
        Divider: true,
        Dialog: true,
        Button: true,
        InputText: true,
        Popover: true,
      },
    },
  })
}

beforeEach(() => {
  api = {
    recordListCancellable: vi.fn(() => ({
      response: () => Promise.resolve({ set: [], filter: {} }),
      cancel: () => {},
    })),
  }
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('CommentBlock prefilter reading the page record', () => {
  it('says the filter needs a record page instead of reporting no comments', async () => {
    const w = mountBlock()
    await flushPromises()

    expect(api.recordListCancellable).not.toHaveBeenCalled()
    expect(w.text()).toContain('block.comment.noRecordContext')
    expect(w.text()).not.toContain('block.comment.noComments')
  })

  it('lists by the page record on a record page', async () => {
    const w = mountBlock({ record: { recordID: '100', moduleID: '7' } })
    await flushPromises()

    expect(api.recordListCancellable).toHaveBeenCalled()
    expect(api.recordListCancellable.mock.calls[0][0].query).toContain("Reference = '100'")
    expect(w.text()).not.toContain('block.comment.noRecordContext')
  })
})
