import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { reactive } from 'vue'
import { compose } from '@planetcrust/human-js'

// A reply shows the name of whoever wrote the comment it answers, and the
// reply dialog the name of its own author: both are fetched into the user
// store before they are read, whoever else is on the page.

const mod = new compose.Module({
  moduleID: '5',
  namespaceID: '1',
  canCreateRecord: true,
  fields: [
    { name: 'Content', kind: 'String', canReadRecordValue: true },
    { name: 'Reference', kind: 'Record' },
    { name: 'ReplyTo', kind: 'Record' },
  ],
})

const people = vi.hoisted(() => ({
  known: new Map(),
  directory: {},
  asked: [],
  presence: [],
}))

vi.mock('@planetcrust/human-vue', () => ({
  usePresence: anchors => people.presence.push(anchors),
  useTyping: () => ({ people: [], typed: () => {}, stopped: () => {} }),
  components: {
    CTypingLine: { template: '<span />' },
    CRichTextInput: {
      name: 'CRichTextInput',
      props: ['modelValue', 'mentionSource'],
      methods: { clear() {} },
      template: '<div class="composer" />',
    },
    CFieldViewer: { template: '<span />' },
    CUserAvatar: { template: '<span />' },
  },
  CEmojiPicker: { template: '<div />' },
  loadEmojiData: () => Promise.resolve([]),
  useModuleStore: () => ({ getByID: () => mod }),
  useUserStore: () => ({
    findByID: id => people.known.get(id),
    resolveUsers: async ids => {
      people.asked.push(...ids)
      ids.forEach(id => people.directory[id] && people.known.set(id, people.directory[id]))
    },
  }),
  useRecordStore: () => ({
    findByID: ({ recordID }) => Promise.resolve(records[recordID] || null),
    getByID: recordID => records[recordID] || null,
  }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const route = reactive({ query: {} })
vi.mock('vue-router', () => ({ useRoute: () => route }))

function comment(recordID, createdBy, replyTo) {
  return {
    recordID,
    moduleID: '5',
    namespaceID: '1',
    createdAt: new Date().toISOString(),
    createdBy,
    values: [
      { name: 'Content', value: `<p>comment ${recordID}</p>` },
      ...(replyTo ? [{ name: 'ReplyTo', value: replyTo }] : []),
    ],
  }
}

// An older comment, outside the loaded page, that a loaded one answers.
const records = { 50: comment('50', '77') }

let api

function mountBlock({ preview = false } = {}) {
  return mount(CommentBlock, {
    props: {
      block: {
        kind: 'Comment',
        blockID: '300',
        options: {
          moduleID: '5',
          contentField: 'Content',
          referenceField: 'Reference',
          replyField: 'ReplyTo',
          sortDirection: 'desc',
        },
      },
      namespace: { namespaceID: '1', slug: 'crm' },
      page: { pageID: '200' },
      record: { recordID: '100', moduleID: '7' },
    },
    attachTo: document.body,
    global: {
      provide: {
        ...(preview ? { blockPreview: true } : {}),
        $ComposeAPI: api,
        $toast: { toastWarning: vi.fn(), toastDanger: vi.fn(), toastErrorHandler: () => () => {} },
        $Auth: { user: { userID: '9' } },
      },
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
  route.query = {}
  Element.prototype.scrollIntoView = vi.fn()
  people.known = new Map()
  people.asked = []
  people.directory = {
    9: { userID: '9', name: 'Me' },
    77: { userID: '77', name: 'Quoted Person' },
  }
  api = {
    recordListCancellable: vi.fn(() => ({
      response: () => Promise.resolve({ set: [comment('11', '9', '50')], filter: {} }),
      cancel: () => {},
    })),
  }
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('CommentBlock replies', () => {
  it('fetches the author of the comment a reply answers and shows their name', async () => {
    const w = mountBlock()
    await settle()

    expect(people.asked).toContain('77')
    const item = w.findAllComponents({ name: 'CommentItem' }).at(0)
    expect(item.props('comment').reply.author.name).toBe('Quoted Person')
  })

  it('fetches the author of a comment opened in the reply dialog', async () => {
    records[60] = comment('60', '88')
    people.directory[88] = { userID: '88', name: 'Dialog Author' }
    const w = mountBlock()
    await settle()

    w.findAllComponents({ name: 'CommentItem' }).at(0).vm.$emit('reply-click', '60')
    await settle()

    expect(people.asked).toContain('88')
  })
})

describe('CommentBlock in the builder preview', () => {
  const toolboxes = w => w.findAll('.comment-toolbox').length
  const announced = () => people.presence.flatMap(anchors => anchors())

  beforeEach(() => {
    people.presence = []
  })

  it('offers the composer and each comment its actions on a page', async () => {
    const w = mountBlock()
    await settle()
    expect(w.find('.composer').exists()).toBe(true)
    expect(toolboxes(w)).toBeGreaterThan(0)
    expect(announced().length).toBeGreaterThan(0)
  })

  it('shows the comments without composer, actions or presence in the preview', async () => {
    const w = mountBlock({ preview: true })
    await settle()
    expect(w.findAllComponents({ name: 'CommentItem' }).length).toBeGreaterThan(0)
    expect(w.find('.composer').exists()).toBe(false)
    expect(toolboxes(w)).toBe(0)
    expect(announced()).toEqual([])
  })
})
