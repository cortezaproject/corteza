import { describe, expect, it } from 'vitest'
import { avatarStack, lastChangeOf } from './projects'

describe('landing card avatars', () => {
  const m = (id, name) => ({ id, name })

  it('shows three people and counts the rest', () => {
    const list = ['Ana Bell', 'Kai Tan', 'Lee Moss', 'Ola Ray', 'Pia Lund'].map((n, i) =>
      m(String(i), n),
    )
    const stack = avatarStack(list)
    expect(stack.shown.map(a => a.initials)).toEqual(['AB', 'KT', 'LM'])
    expect(stack.more).toBe(2)
    expect(avatarStack(list.slice(0, 3)).more).toBe(0)
    expect(avatarStack([]).shown).toEqual([])
  })

  it('gives two people distinct initials when their names start alike', () => {
    const stack = avatarStack([m('1', 'test_user'), m('2', 'test.bar@mail.con'), m('3', 'Tom')])
    expect(stack.shown.map(a => a.initials)).toEqual(['TU', 'TB', 'TO'])
    const same = avatarStack([m('1', 'Ana Bell'), m('2', 'Ana Brown')])
    const initials = same.shown.map(a => a.initials)
    expect(new Set(initials).size).toBe(2)
    expect(initials[0]).toBe('AB')
  })
})

describe('when a project last changed', () => {
  it('takes the latest of the project row and its last recorded action', () => {
    const p = { createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-02-01T00:00:00Z' }
    expect(lastChangeOf(p, '2026-03-01T00:00:00Z')).toBe('2026-03-01T00:00:00Z')
    expect(lastChangeOf(p, '2026-01-15T00:00:00Z')).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf(p)).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf({ createdAt: '2026-01-01T00:00:00Z' })).toBe('2026-01-01T00:00:00Z')
  })
})
