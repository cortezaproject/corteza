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
    CPill: { template: '<span><slot /></span>' },
    CUserAvatar: { template: '<span />' },
  },
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import DeskBoard from './DeskBoard.vue'

// Ann and Bob are members of project A; Cy is of project B only. r1 waits
// unassigned, r2 is Ann's, r3 is a project the viewer may not change.
const req = (id, assigneeID, project = 'A') => ({
  id,
  ref: id.toUpperCase(),
  title: `Request ${id}`,
  priority: 'medium',
  assigneeID,
  createdAt: '2026-11-01',
  project,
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

const mountBoard = (props = {}) =>
  mount(DeskBoard, {
    props: {
      requests: [req('r1', ''), req('r2', 'ann'), req('r3', 'bob')],
      people: ['ann', 'bob', 'cy'].map(id => ({ id, name: id })),
      nameOf: id => id,
      lineOf: () => '',
      optionsFor,
      ...props,
    },
    global: { mocks: { $t: k => k } },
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
    expect(w.find('[data-test-id="board-move-r3"]').exists()).toBe(false)
  })
})
