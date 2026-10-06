import { describe, expect, it } from 'vitest'
import { avatarStack } from './avatars'

describe('avatarStack', () => {
  const m = (id: string, name: string) => ({ id, name })

  it('shows three people and counts the rest', () => {
    const list = ['Ana Bell', 'Kai Tan', 'Lee Moss', 'Ola Ray', 'Pia Lund'].map((n, i) =>
      m(String(i), n),
    )
    const stack = avatarStack(list)
    expect(stack.shown.map(a => a.initials)).toEqual(['AB', 'KT', 'LM'])
    expect(stack.more).toBe(2)
    expect(avatarStack(list.slice(0, 3)).more).toBe(0)
    expect(avatarStack([]).shown).toEqual([])
    expect(avatarStack(list, 5).more).toBe(0)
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
