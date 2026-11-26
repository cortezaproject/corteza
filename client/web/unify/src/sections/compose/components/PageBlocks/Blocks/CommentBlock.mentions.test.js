import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive } from 'vue'
import { compose } from '@planetcrust/human-js'

// A Comments block with mentions on hands its composer a source of people who
// can read the comments, and tells the server which saved comment to scan for
// mentions. That notification is a side effect: when it fails the comment has
// still been posted.

const mod = new compose.Module({
  moduleID: '5',
  namespaceID: '1',
  canCreateRecord: true,
  fields: [
    { name: 'Content', kind: 'String', canReadRecordValue: true },
    { name: 'Reference', kind: 'Record' },
  ],
})

const typing = vi.hoisted(() => ({ on: [], typed: () => {}, stopped: () => {} }))

vi.mock('@planetcrust/human-vue', () => ({
  usePresence: () => {},
  useTyping: (anchor, thread) => ({
    people: [],
    typed: () => typing.on.push(['typed', anchor.value, thread.value]),
    stopped: () => typing.on.push(['stopped', anchor.value, thread.value]),
  }),
  components: {
    CTypingLine: { template: '<span />' },
    CRichTextInput: {
      name: 'CRichTextInput',
      props: ['modelValue', 'mentionSource'],
      emits: ['update:modelValue', 'submit'],
      methods: { clear() {} },
      template: '<div class="composer" />',
    },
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

const MENTION =
  '<p><span data-type="mention" class="mention" data-id="42" data-label="Ann" data-mention-suggestion-char="@">@Ann</span></p>'

let api
let toast

function comment(recordID) {
  return {
    recordID,
    moduleID: '5',
    namespaceID: '1',
    createdAt: new Date().toISOString(),
    createdBy: '9',
    values: [{ name: 'Content', value: `<p>comment ${recordID}</p>` }],
  }
}

function mountBlock({ mentions = true } = {}) {
  return mount(CommentBlock, {
    props: {
      block: {
        kind: 'Comment',
        blockID: '300',
        options: {
          moduleID: '5',
          contentField: 'Content',
          referenceField: 'Reference',
          sortDirection: 'desc',
          mentions,
        },
      },
      namespace: { namespaceID: '1', slug: 'crm' },
      page: { pageID: '200' },
      record: { recordID: '100', moduleID: '7' },
    },
    attachTo: document.body,
    global: {
      provide: { $ComposeAPI: api, $toast: toast, $Auth: { user: { userID: '9' } } },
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

const CommentBlock = (await import('./CommentBlock.vue')).default

async function settle() {
  await flushPromises()
  await new Promise(r => setTimeout(r, 350))
  await flushPromises()
}

beforeEach(() => {
  typing.on = []
  route.query = {}
  Element.prototype.scrollIntoView = vi.fn()
  toast = { toastWarning: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: vi.fn(() => () => {}) }
  api = {
    recordListCancellable: vi.fn(() => ({
      response: () => Promise.resolve({ set: [comment('11'), comment('12')], filter: {} }),
      cancel: () => {},
    })),
    recordCreate: vi.fn(async r => ({ ...comment('13'), values: r.values })),
    recordUpdate: vi.fn(async r => r),
    notificationMentionUsers: vi.fn(async () => ({
      set: [
        { userID: '42', name: 'Ann', handle: 'ann' },
        { userID: '43', name: '', handle: 'bo' },
      ],
    })),
    notificationMentionNotify: vi.fn(async () => ({ notified: ['42'] })),
  }
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('CommentBlock mentions', () => {
  it('gives the composer people who can read the comments of this record', async () => {
    const w = mountBlock()
    await settle()

    const source = w.findComponent({ name: 'CRichTextInput' }).props('mentionSource')
    expect(typeof source).toBe('function')

    expect(await source('an')).toEqual([
      { id: '42', label: 'Ann' },
      { id: '43', label: 'bo' },
    ])
    expect(api.notificationMentionUsers).toHaveBeenCalledWith({
      namespaceID: '1',
      pageID: '200',
      blockID: '300',
      referenceID: '100',
      query: 'an',
    })
  })

  it('offers no mentions when the block has them off', async () => {
    const w = mountBlock({ mentions: false })
    await settle()

    expect(w.findComponent({ name: 'CRichTextInput' }).props('mentionSource')).toBeUndefined()
  })

  it('asks the server to notify the people a posted comment mentions', async () => {
    const w = mountBlock()
    await settle()

    const composer = w.findComponent({ name: 'CRichTextInput' })
    composer.vm.$emit('update:modelValue', MENTION)
    composer.vm.$emit('submit')
    await settle()

    expect(api.recordCreate).toHaveBeenCalled()
    expect(api.notificationMentionNotify).toHaveBeenCalledWith({
      namespaceID: '1',
      pageID: '200',
      blockID: '300',
      recordID: '13',
    })
  })

  it('does not call the notifier for a comment without mentions', async () => {
    const w = mountBlock()
    await settle()

    const composer = w.findComponent({ name: 'CRichTextInput' })
    composer.vm.$emit('update:modelValue', '<p>plain</p>')
    composer.vm.$emit('submit')
    await settle()

    expect(api.recordCreate).toHaveBeenCalled()
    expect(api.notificationMentionNotify).not.toHaveBeenCalled()
  })

  it('keeps the comment posted when notifying fails, and only warns', async () => {
    api.notificationMentionNotify.mockRejectedValue(new Error('boom'))
    const w = mountBlock()
    await settle()

    const composer = w.findComponent({ name: 'CRichTextInput' })
    composer.vm.$emit('update:modelValue', MENTION)
    composer.vm.$emit('submit')
    await settle()

    expect(toast.toastWarning).toHaveBeenCalledWith('block.comment.error.mentionNotifyFailed')
    expect(toast.toastDanger).not.toHaveBeenCalled()
    expect(toast.toastErrorHandler).not.toHaveBeenCalled()
    expect(composer.props('modelValue')).toBe('')
  })

  it('notifies after an edit too', async () => {
    const w = mountBlock()
    await settle()

    const item = w.findAllComponents({ name: 'CommentItem' })[0]
    item.vm.$emit('edit', { title: '', content: MENTION })
    await settle()

    expect(api.recordUpdate).toHaveBeenCalled()
    expect(api.notificationMentionNotify).toHaveBeenCalledWith(
      expect.objectContaining({ recordID: item.props('comment').recordID }),
    )
  })

  it('scrolls to and flashes the comment the link names', async () => {
    route.query = { comment: '12' }
    const w = mountBlock()
    await settle()

    const el = w.find('[data-comment-id="12"]')
    expect(el.exists()).toBe(true)
    expect(el.element.scrollIntoView).toHaveBeenCalled()
    expect(el.classes()).toContain('comment-flash')
  })

  it("says the person is typing in this record's comments, and stops when the box empties", async () => {
    const w = mountBlock()
    await settle()
    const composer = w.findComponent({ name: 'CRichTextInput' })

    composer.vm.$emit('update:modelValue', '<p>Looking</p>')
    await flushPromises()
    composer.vm.$emit('update:modelValue', '<p></p>')
    await flushPromises()

    const anchor = 'corteza::compose:record/1/7/100'
    const thread = 'corteza::compose:module/1/5'
    expect(typing.on).toEqual([
      ['typed', anchor, thread],
      ['stopped', anchor, thread],
    ])
  })
})
