import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    // Stands in for the shared draggable: renders its items and lets a test
    // emit the moves SortableJS would, which jsdom cannot produce.
    CDraggableList: {
      name: 'CDraggableList',
      props: ['modelValue', 'dragKey', 'group'],
      emits: ['update:modelValue', 'start', 'add', 'end'],
      template: '<div><slot /></div>',
    },
    CInputSelect: { template: '<div />' },
    CEntityTag: { props: ['name'], template: '<span>{{ name }}</span>' },
    CPill: { template: '<span><slot /></span>' },
    CTypeChip: { props: ['label'], template: '<span>{{ label }}</span>' },
    CUserAvatar: { template: '<span />' },
  },
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k, locale: { value: 'en' } }) }))

import DeskBoard from './DeskBoard.vue'

// Ann and Bob are members of project A; Cy is of project B only. r1 waits
// unassigned, r2 is Ann's, r3 is a project the viewer may not change.
const req = (id, assigneeID, project = 'A', more = {}) => ({
  id,
  ref: id.toUpperCase(),
  title: `Request ${id}`,
  type: 'incident',
  status: assigneeID ? 'assigned' : 'new',
  priority: 'medium',
  assigneeID,
  createdAt: '2026-11-01',
  canUpdate: id !== 'r3',
  project,
  ...more,
})
const MEMBERS = { A: ['ann', 'bob'], B: ['cy'] }
// As the desk offers them: back to nobody when assigned, then every member
// of the project, the current one included.
const optionsFor = r =>
  r.id === 'r3'
    ? []
    : [
        ...(r.assigneeID ? [{ id: 'unassign', name: 'Unassigned' }] : []),
        ...MEMBERS[r.project].map(id => ({ id, name: id })),
      ]

const toast = { toastInfo: vi.fn() }

const mountBoard = (props = {}) =>
  mount(DeskBoard, {
    props: {
      requests: [req('r1', ''), req('r2', 'ann'), req('r3', 'bob')],
      people: ['ann', 'bob', 'cy'].map(id => ({ id, name: id })),
      nameOf: id => id,
      kindOf: r => ({ label: `kind-${r.type}`, icon: 'pi pi-x', hue: 'red' }),
      optionsFor,
      ...props,
    },
    global: { mocks: { $t: k => k }, provide: { $toast: toast } },
  })

const lists = w => w.findAllComponents({ name: 'CDraggableList' })
const listOf = (w, key) => lists(w).find(l => l.props('dragKey') === key)
const idsIn = (w, key) =>
  w
    .findAll(`[data-test-id="board-column-${key || 'unassigned'}"] article`)
    .map(a => a.attributes('data-request-id'))

// What SortableJS does on a drop: takes the card out of one list, puts it in
// another, then reports the add and the end.
const drop = async (w, request, fromKey, toKey) => {
  const from = listOf(w, fromKey)
  const to = listOf(w, toKey)
  from.vm.$emit('start', { item: request, fromKey })
  await nextTick()
  from.vm.$emit(
    'update:modelValue',
    from.props('modelValue').filter(r => r.id !== request.id),
  )
  to.vm.$emit('update:modelValue', [...to.props('modelValue'), request])
  to.vm.$emit('add', { item: request, fromKey, toKey })
  from.vm.$emit('end', { item: request, fromKey, toKey })
  await nextTick()
}

// The board lets a card be carried to another member of its project, or back
// to nobody; every other column refuses it, and a move that does not stick
// puts the card back where the requests say it is.
describe('DeskBoard', () => {
  it('moves a card dropped on a member to them, and one dropped on Unassigned to nobody', async () => {
    const w = mountBoard()
    const [r1, r2] = w.props('requests')
    await drop(w, r1, '', 'bob')
    await drop(w, r2, 'ann', '')
    expect(w.emitted('move')).toEqual([
      [r1, 'bob'],
      [r2, 'unassign'],
    ])
  })

  it('opens a column only to the card’s own move options', () => {
    const w = mountBoard()
    const { put } = listOf(w, '').props('group')
    const can = (id, key) =>
      put({ el: { dataset: { dragKey: key } } }, null, { dataset: { requestId: id } })
    expect(can('r1', 'ann')).toBe(true)
    expect(can('r1', 'cy')).toBe(false)
    expect(can('r1', '')).toBe(false)
    expect(can('r2', '')).toBe(true)
    expect(can('r2', 'ann')).toBe(false)
    expect(can('r3', 'ann')).toBe(false)
  })

  it('fades the columns a carried card cannot go to', async () => {
    const w = mountBoard()
    listOf(w, '').vm.$emit('start', { item: w.props('requests')[0], fromKey: '' })
    await nextTick()
    const state = key => w.get(`[data-test-id="board-column-${key}"]`).attributes('data-drop')
    expect([state('ann'), state('bob'), state('cy'), state('unassigned')]).toEqual([
      'open',
      'open',
      'closed',
      'closed',
    ])
    expect(w.get('[data-test-id="board-column-cy"]').classes()).toContain('opacity-50')
  })

  it('puts the card back when its move ends without the requests changing', async () => {
    const w = mountBoard()
    await drop(w, w.props('requests')[0], '', 'bob')
    await w.setProps({ moving: 'r1' })
    expect(idsIn(w, 'bob')).toContain('r1')
    await w.setProps({ moving: '' })
    expect(idsIn(w, '')).toEqual(['r1'])
    expect(idsIn(w, 'bob')).not.toContain('r1')
  })

  it('holds a change to the requests until the card in hand is dropped', async () => {
    const w = mountBoard()
    listOf(w, '').vm.$emit('start', { item: w.props('requests')[0], fromKey: '' })
    await w.setProps({ requests: [...w.props('requests'), req('r4', 'cy', 'B')] })
    expect(idsIn(w, 'cy')).toEqual([])
    listOf(w, '').vm.$emit('end', { fromKey: '', toKey: '' })
    await nextTick()
    expect(idsIn(w, 'cy')).toEqual(['r4'])
  })

  it('opens a ticket on click, Enter and Space, and lets only a movable card be carried', async () => {
    const w = mountBoard()
    const open = w.get('[data-test-id="board-open-r1"]')
    await open.trigger('click')
    await open.trigger('keydown', { key: 'Enter' })
    await open.trigger('keydown', { key: ' ' })
    expect(w.emitted('open')).toEqual([['r1'], ['r1'], ['r1']])
    expect(w.get('[data-test-id="board-card-r1"]').attributes()).toHaveProperty('data-drag-item')
    expect(w.get('[data-test-id="board-card-r3"]').attributes()).not.toHaveProperty(
      'data-drag-item',
    )
  })

  it('lays out a column for each open status or priority, empty ones included', async () => {
    const w = mountBoard({ group: 'status' })
    const keys = () =>
      w.findAll('[data-test-id^="board-column-"]').map(c => c.attributes('data-test-id'))
    expect(keys().filter(k => k !== 'board-column-count')).toEqual(
      ['new', 'assigned', 'in_progress', 'waiting_customer', 'waiting_third_party'].map(
        k => `board-column-${k}`,
      ),
    )
    expect(idsIn(w, 'new')).toEqual(['r1'])
    expect(idsIn(w, 'assigned')).toEqual(['r2', 'r3'])
    await w.setProps({
      group: 'priority',
      requests: [req('r1', '', 'A', { priority: 'critical' }), req('r2', 'ann')],
    })
    expect(keys().filter(k => k !== 'board-column-count')).toEqual(
      ['critical', 'high', 'medium', 'low'].map(k => `board-column-${k}`),
    )
    expect(idsIn(w, 'critical')).toEqual(['r1'])
    expect(idsIn(w, 'medium')).toEqual(['r2'])
  })

  it('changes the status of a card dropped on its column', async () => {
    const w = mountBoard({ group: 'status' })
    const [r1] = w.props('requests')
    await drop(w, r1, 'new', 'in_progress')
    expect(w.emitted('change')).toEqual([[r1, { status: 'in_progress' }]])
    expect(w.emitted('move')).toBeUndefined()
  })

  it('keeps a card in its priority column and says where priority comes from', async () => {
    toast.toastInfo.mockClear()
    const w = mountBoard({ group: 'priority' })
    const [r1] = w.props('requests')
    const { put } = listOf(w, 'medium').props('group')
    listOf(w, 'medium').vm.$emit('start', { item: r1, fromKey: 'medium' })
    expect(
      put({ el: { dataset: { dragKey: 'critical' } } }, null, { dataset: { requestId: 'r1' } }),
    ).toBe(false)
    listOf(w, 'medium').vm.$emit('end', { item: r1, fromKey: 'medium', toKey: 'medium' })
    await nextTick()
    expect(w.emitted('change')).toBeUndefined()
    expect(toast.toastInfo).toHaveBeenCalledWith(
      'project.console.desk.board.priorityFromClass',
      'project.console.desk.board.priorityFromClassTitle',
    )

    toast.toastInfo.mockClear()
    listOf(w, 'medium').vm.$emit('start', { item: r1, fromKey: 'medium' })
    listOf(w, 'medium').vm.$emit('end', { item: r1, fromKey: 'medium', toKey: 'medium' })
    expect(toast.toastInfo).not.toHaveBeenCalled()
  })

  it('opens every other status column to a card the viewer may change, and none to one they may not', async () => {
    const w = mountBoard({ group: 'status' })
    const { put } = listOf(w, 'new').props('group')
    const can = (id, key) =>
      put({ el: { dataset: { dragKey: key } } }, null, { dataset: { requestId: id } })
    expect(can('r1', 'waiting_customer')).toBe(true)
    expect(can('r1', 'new')).toBe(false)
    expect(can('r3', 'in_progress')).toBe(false)
    expect(w.get('[data-test-id="board-card-r3"]').attributes()).not.toHaveProperty(
      'data-drag-item',
    )
  })

  it('names a card’s type, priority, owner, status and age, leaving off what the columns stand for', async () => {
    const w = mountBoard()
    const has = what => w.find(`[data-test-id="board-${what}-r2"]`).exists()
    expect(w.get('[data-test-id="board-type-r2"]').text()).toBe('kind-incident')
    expect([has('priority'), has('owner'), has('status'), has('opened')]).toEqual([
      true,
      false,
      true,
      true,
    ])
    await w.setProps({ group: 'status' })
    expect([has('priority'), has('owner'), has('status')]).toEqual([true, true, false])
    await w.setProps({ group: 'priority' })
    expect([has('priority'), has('owner'), has('status')]).toEqual([false, true, true])
    expect(has('project')).toBe(false)
    await w.setProps({
      projectOf: r => ({ name: `Project ${r.project}`, icon: 'pi pi-x', hue: 'teal' }),
    })
    expect(w.get('[data-test-id="board-project-r2"]').text()).toBe('Project A')
  })

  it('shows a running clock at the end of a card’s footer, else when it was opened', () => {
    // Raised a day ago against a resolve target of an hour: breached.
    const sla = {
      policy: 'standard',
      respondMins: 30,
      resolveMins: 60,
      respondBy: new Date(Date.now() - 23 * 3600000).toISOString(),
      resolveBy: new Date(Date.now() - 23 * 3600000).toISOString(),
      respondedAt: new Date(Date.now() - 23.5 * 3600000).toISOString(),
      pausedAt: '',
    }
    const w = mountBoard({ requests: [req('r1', '', 'A', { sla }), req('r2', 'ann')] })
    const footer = id => w.get(`[data-request-id="${id}"] .border-t`)
    expect(footer('r1').find('[data-test-id="board-sla-r1"]').attributes('data-state')).toBe(
      'breached',
    )
    expect(w.find('[data-test-id="board-opened-r1"]').exists()).toBe(false)
    expect(footer('r2').find('[data-test-id="board-opened-r2"]').exists()).toBe(true)
    expect(w.find('[data-test-id="board-sla-r2"]').exists()).toBe(false)
  })
})
