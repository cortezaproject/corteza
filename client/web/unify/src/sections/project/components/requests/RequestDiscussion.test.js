import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

vi.mock('@planetcrust/human-vue', async () => {
  const { computed, toValue } = await import('vue')
  return {
    components: {
      CRichTextInput: {
        name: 'CRichTextInput',
        props: ['modelValue', 'mentionSource', 'placeholder'],
        emits: ['update:modelValue', 'submit'],
        template: '<div />',
      },
      CPill: { template: '<span><slot /></span>' },
      CUserAvatar: { template: '<span />' },
    },
    useDecoratedMentions: html => computed(() => toValue(html)),
    hue: () => ({ bg: '', border: '', ring: '', text: '' }),
  }
})

vi.mock('@planetcrust/human-js', () => ({ sanitizeHtml: html => html }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, te: () => true, locale: ref('en') }) }))

const query = { value: {} }
vi.mock('vue-router', () => ({ useRoute: () => ({ query: query.value }) }))

const mayRaise = { value: true }
vi.mock('../../composables/useAreaCapability', async () => {
  const { computed } = await import('vue')
  return { useAreaCapability: () => computed(() => mayRaise.value) }
})

vi.mock('../../stores/console', () => ({
  useConsoleStore: () => ({
    currentUserID: 'me',
    // A user the viewer may not look up reads masked, named by their ID.
    userById: id => (id === 'ann' ? { id, name: 'ann' } : null),
    ensureUsers: () => {},
  }),
}))

import RequestDiscussion from './RequestDiscussion.vue'

const Button = {
  props: ['label', 'disabled'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}

// A popup menu that lists its items as buttons.
const Menu = {
  props: ['model'],
  methods: { show() {} },
  template:
    '<div><button v-for="i in model" :key="i.key" :data-tool="i.key" @click="i.command()">{{ i.label }}</button></div>',
}

const MEMBERS = ['me', 'ann', 'bob'].map(id => ({
  id,
  name: id.toUpperCase(),
  roles: id === 'ann' ? ['builder'] : [],
}))
const mention = id => `<span data-type="mention" data-id="${id}">@${id}</span>`

const apiWith = messages => {
  let list = messages
  return {
    projectRequestMessages: vi.fn(() => Promise.resolve(list)),
    projectRequestPeople: vi.fn(() =>
      Promise.resolve({
        people: [],
        eligible: ['me', 'ann', 'bob'],
        names: { ann: 'Ann Bell', bob: 'Bob Stone' },
      }),
    ),
    projectRequestPostMessage: vi.fn(({ body }) => {
      const m = {
        messageID: `M${list.length + 1}`,
        body,
        createdBy: 'me',
        createdAt: '2026-11-03T10:00:00Z',
      }
      list = [...list, m]
      return Promise.resolve(m)
    }),
    projectRequestEditMessage: vi.fn(({ messageID, body }) =>
      Promise.resolve({
        ...list.find(m => m.messageID === messageID),
        body,
        updatedAt: '2026-11-03T11:00:00Z',
      }),
    ),
    projectRequestCreate: vi.fn(() => Promise.resolve({ requestID: 'B1', ref: 'BLG-0001' })),
  }
}

const mountDiscussion = async ({
  messages = [],
  request = {},
  editable = true,
  privacy = false,
} = {}) => {
  const api = apiWith(messages)
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: vi.fn(() => vi.fn()) }
  const w = mount(RequestDiscussion, {
    props: {
      project: { projectID: 'V1' },
      request: { id: 'R1', type: 'incident', status: 'in_progress', archived: false, ...request },
      members: MEMBERS,
      editable,
      privacy,
    },
    global: {
      mocks: { $t: k => k },
      provide: { $SystemAPI: api, $toast: toast },
      stubs: { Button, Menu },
      directives: { tooltip: {} },
    },
  })
  await flushPromises()
  return { w, api, toast }
}

const MESSAGES = [
  {
    messageID: 'M1',
    body: `<p>${mention('me')} the export fails</p>`,
    createdBy: 'ann',
    createdAt: '2026-11-03T09:00:00Z',
  },
  {
    messageID: 'M2',
    body: '<p>Retry it nightly</p><p>and alert</p>',
    createdBy: 'me',
    createdAt: '2026-11-03T09:30:00Z',
    updatedAt: '2026-11-03T09:40:00Z',
  },
]

describe('RequestDiscussion', () => {
  it('lists the messages and posts a new one with mentions offered from who reads it', async () => {
    query.value = {}
    const { w, api } = await mountDiscussion({ messages: MESSAGES })

    expect(w.findAll('[data-test-id^="request-message-body-"]').map(b => b.html())).toHaveLength(2)
    expect(w.find('[data-test-id="request-message-edited-M2"]').exists()).toBe(true)
    expect(w.find('[data-test-id="request-message-edited-M1"]').exists()).toBe(false)

    const composer = w
      .findAllComponents({ name: 'CRichTextInput' })
      .find(c => c.attributes('data-test-id') === 'request-discussion-input')
    expect(await composer.props('mentionSource')('')).toEqual([
      { id: 'ann', label: 'Ann Bell', hint: 'project.roles.builder.label' },
      { id: 'bob', label: 'Bob Stone', hint: '' },
    ])
    expect((await composer.props('mentionSource')('sto')).map(p => p.id)).toEqual(['bob'])

    composer.vm.$emit('update:modelValue', `<p>${mention('bob')} take a look</p>`)
    await flushPromises()
    await w.find('[data-test-id="request-discussion-post"]').trigger('click')
    await flushPromises()

    expect(api.projectRequestPostMessage).toHaveBeenCalledWith({
      projectID: 'V1',
      requestID: 'R1',
      body: `<p>${mention('bob')} take a look</p>`,
    })
    expect(w.find('[data-test-id="request-message-M3"]').exists()).toBe(true)
  })

  it('lets only the author edit, and picks out the message a link names', async () => {
    query.value = { message: 'M1' }
    const { w, api } = await mountDiscussion({ messages: MESSAGES })

    expect(w.find('[data-test-id="request-message-M1"] [data-tool="edit"]').exists()).toBe(false)
    expect(w.find('[data-test-id="request-message-picked-M1"]').text()).toContain('mentionedHere')
    expect(w.find('[data-test-id="request-message-picked-M2"]').exists()).toBe(false)

    await w.find('[data-test-id="request-message-M2"] [data-tool="edit"]').trigger('click')
    const input = w
      .findAllComponents({ name: 'CRichTextInput' })
      .find(c => c.attributes('data-test-id') === 'request-message-input-M2')
    input.vm.$emit('update:modelValue', '<p>Retry it hourly</p>')
    await flushPromises()
    await w.find('[data-test-id="request-message-save-M2"]').trigger('click')
    await flushPromises()

    expect(api.projectRequestEditMessage).toHaveBeenCalledWith({
      projectID: 'V1',
      requestID: 'R1',
      messageID: 'M2',
      body: '<p>Retry it hourly</p>',
    })
    expect(w.find('[data-test-id="request-message-body-M2"]').html()).toContain('Retry it hourly')
  })

  it('makes a backlog item from a message and offers it as the resolution note while in progress', async () => {
    query.value = {}
    mayRaise.value = true
    const { w, api } = await mountDiscussion({ messages: MESSAGES })

    await w.find('[data-test-id="request-message-M2"] [data-tool="make-backlog"]').trigger('click')
    await flushPromises()
    expect(api.projectRequestCreate).toHaveBeenCalledWith({
      projectID: 'V1',
      type: 'issue_backlog',
      parentID: 'R1',
      title: 'Retry it nightly',
      description: 'Retry it nightly\n\nand alert',
    })
    expect(w.emitted('backlog-made')).toHaveLength(1)

    await w
      .find('[data-test-id="request-message-M2"] [data-tool="use-as-resolution"]')
      .trigger('click')
    expect(w.emitted('use-as-resolution')[0]).toEqual(['Retry it nightly\n\nand alert'])
  })

  it('reads an empty discussion however the client hands it back', async () => {
    query.value = {}
    const { w, api } = await mountDiscussion()
    api.projectRequestMessages.mockResolvedValueOnce({ response: null })
    await w.setProps({ request: { id: 'R2', type: 'incident', status: 'new', archived: false } })
    await flushPromises()
    expect(w.find('[data-test-id="request-discussion-failed"]').exists()).toBe(false)
    expect(w.find('[data-test-id="request-discussion-empty"]').exists()).toBe(true)
  })

  it('asks for care with personal data on a privacy request only', async () => {
    query.value = {}
    const plain = await mountDiscussion()
    expect(plain.w.find('[data-test-id="request-discussion-privacy"]').exists()).toBe(false)
    const privacy = await mountDiscussion({ privacy: true })
    expect(privacy.w.find('[data-test-id="request-discussion-privacy"]').text()).toContain(
      'privacyNote',
    )
  })

  it('offers no tools where they do not apply', async () => {
    query.value = {}
    mayRaise.value = false
    const { w } = await mountDiscussion({ messages: MESSAGES, request: { status: 'new' } })
    expect(w.find('[data-tool="make-backlog"], [data-tool="use-as-resolution"]').exists()).toBe(
      false,
    )

    mayRaise.value = true
    const backlog = await mountDiscussion({
      messages: MESSAGES,
      request: { type: 'issue_backlog' },
      editable: false,
    })
    expect(
      backlog.w.find('[data-tool="make-backlog"], [data-tool="use-as-resolution"]').exists(),
    ).toBe(false)

    const archived = await mountDiscussion({ messages: MESSAGES, request: { archived: true } })
    expect(
      archived.w.find('[data-tool="make-backlog"], [data-tool="use-as-resolution"]').exists(),
    ).toBe(false)
    expect(archived.w.find('[data-test-id="request-discussion-input"]').exists()).toBe(false)
    expect(archived.w.find('[data-test-id="request-message-M2"] [data-tool="edit"]').exists()).toBe(
      false,
    )
  })
})
