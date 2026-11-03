import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputSelect: {
      name: 'CInputSelect',
      props: ['options', 'modelValue', 'placeholder', 'disabled'],
      emits: ['update:modelValue'],
      template: '<div />',
    },
    CUserAvatar: { template: '<span />' },
  },
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('../../stores/console', () => ({
  useConsoleStore: () => ({ currentUserID: 'me', userById: () => null, ensureUsers: () => {} }),
}))

import RequestPeople from './RequestPeople.vue'

const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button v-bind="$attrs" @click="$emit(\'click\')">{{ label }}</button>',
}

const MEMBERS = ['me', 'ann', 'bob', 'cy', 'dee'].map(id => ({ id, name: id.toUpperCase() }))

// The API as the server answers it: who is on request R1 and who reads it.
const apiWith = people => {
  let on = people
  const answer = () => Promise.resolve({ people: on, eligible: MEMBERS.map(m => m.id) })
  return {
    projectRequestPeople: vi.fn(answer),
    projectRequestAddPerson: vi.fn(({ userID, kind }) => {
      on = [...on.filter(p => p.userID !== userID), { userID, kind }]
      return answer()
    }),
    projectRequestRemovePerson: vi.fn(({ userID }) => {
      on = on.filter(p => p.userID !== userID)
      return answer()
    }),
  }
}

const mountPeople = async ({ people = [], editable = false, request = {} } = {}) => {
  const api = apiWith(people)
  const w = mount(RequestPeople, {
    props: {
      project: { projectID: 'V1' },
      request: { id: 'R1', assigneeID: 'ann', archived: false, ...request },
      members: MEMBERS,
      editable,
    },
    global: {
      mocks: { $t: k => k },
      provide: { $SystemAPI: api },
      stubs: { Button },
      directives: { tooltip: {} },
    },
  })
  await flushPromises()
  return { w, api }
}

const pills = (w, kind) =>
  w
    .findAll(`[data-test-id="request-${kind}s"] [data-test-id^="request-person-"]`)
    .filter(p => !p.attributes('data-test-id').startsWith('request-person-remove-'))
    .map(p => p.attributes('data-test-id').replace('request-person-', ''))
const picker = (w, kind) =>
  w
    .findAllComponents({ name: 'CInputSelect' })
    .find(c => c.props('placeholder').endsWith(`add.${kind}`))

// A request's collaborators and watchers: anyone who reads it may watch it,
// anyone who may change it adds and removes people among those who read it.
describe('RequestPeople', () => {
  it('lets a reader watch the request and stop, and change nobody else', async () => {
    const { w, api } = await mountPeople({ people: [{ userID: 'bob', kind: 'collaborator' }] })
    expect(pills(w, 'collaborator')).toEqual(['bob'])
    expect(pills(w, 'watcher')).toEqual([])
    expect(picker(w, 'watcher')).toBeUndefined()
    expect(w.find('[data-test-id="request-person-remove-bob"]').exists()).toBe(false)

    await w.get('[data-test-id="request-watch"]').trigger('click')
    await flushPromises()
    expect(api.projectRequestAddPerson).toHaveBeenCalledWith({
      projectID: 'V1',
      requestID: 'R1',
      userID: 'me',
      kind: 'watcher',
    })
    expect(pills(w, 'watcher')).toEqual(['me'])
    expect(w.get('[data-test-id="request-watch"]').text()).toBe(
      'project.console.requests.people.stopWatching',
    )

    await w.get('[data-test-id="request-person-remove-me"]').trigger('click')
    await flushPromises()
    expect(api.projectRequestRemovePerson).toHaveBeenCalledWith({
      projectID: 'V1',
      requestID: 'R1',
      userID: 'me',
    })
    expect(pills(w, 'watcher')).toEqual([])
    expect(w.emitted('changed')).toHaveLength(2)
  })

  it('offers an editor the readers not on it yet, and removes anyone', async () => {
    const { w, api } = await mountPeople({
      editable: true,
      people: [{ userID: 'bob', kind: 'watcher' }],
    })
    const offered = picker(w, 'collaborator')
      .props('options')
      .map(o => o.id)
    expect(offered).toEqual(['cy', 'dee', 'me'])

    picker(w, 'collaborator').vm.$emit('update:modelValue', 'cy')
    await flushPromises()
    expect(api.projectRequestAddPerson).toHaveBeenCalledWith({
      projectID: 'V1',
      requestID: 'R1',
      userID: 'cy',
      kind: 'collaborator',
    })
    expect(pills(w, 'collaborator')).toEqual(['cy'])

    await w.get('[data-test-id="request-person-remove-bob"]').trigger('click')
    await flushPromises()
    expect(pills(w, 'watcher')).toEqual([])
  })

  it('offers Watch to nobody who works it, and nothing on an archived request', async () => {
    let { w } = await mountPeople({ request: { assigneeID: 'me' } })
    expect(w.find('[data-test-id="request-watch"]').exists()).toBe(false)
    ;({ w } = await mountPeople({ people: [{ userID: 'me', kind: 'collaborator' }] }))
    expect(w.find('[data-test-id="request-watch"]').exists()).toBe(false)
    ;({ w } = await mountPeople({
      editable: true,
      people: [{ userID: 'bob', kind: 'watcher' }],
      request: { archived: true },
    }))
    expect(w.find('[data-test-id="request-watch"]').exists()).toBe(false)
    expect(w.findAllComponents({ name: 'CInputSelect' })).toHaveLength(0)
    expect(w.find('[data-test-id="request-person-remove-bob"]').exists()).toBe(false)
  })
})
