import { describe, expect, it } from 'vitest'
import {
  avatarStack,
  userAvatarColors,
  userAvatarPerson,
  userAvatarSrc,
  userDisplayName,
} from './avatars'

describe('avatarStack', () => {
  const m = (id: string, name: string) => ({ id, name })

  it('draws someone hidden as a ?, however many', () => {
    const hidden = (id: string) => ({ id, name: 'Someone you cannot see', hidden: true })
    const stack = avatarStack([hidden('1'), m('2', 'Ana Bell'), hidden('3')])
    expect(stack.shown.map(a => a.initials)).toEqual(['?', 'AB', '?'])
  })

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

describe('userAvatarSrc', () => {
  it('serves only an uploaded picture; initials users have none', () => {
    const meta = (avatarKind: string, avatarID = '42') => ({ meta: { avatarID, avatarKind } })

    expect(userAvatarSrc('/api/system', meta('avatar'))).toBe(
      '/api/system/attachment/avatar/42/original/profile-photo-avatar',
    )
    expect(userAvatarSrc('/api/system', meta('avatar-initials'))).toBe('')
    expect(userAvatarSrc('/api/system', meta(''))).toBe('')
    expect(userAvatarSrc('/api/system', meta('avatar', '0'))).toBe('')
    expect(userAvatarSrc('/api/system', undefined)).toBe('')
  })
})

describe('userAvatarColors', () => {
  it("takes the user's colours and leaves a missing one to the theme", () => {
    expect(userAvatarColors({ meta: { avatarColor: '#fff', avatarBgColor: '#123' } })).toEqual({
      color: '#fff',
      bgColor: '#123',
    })
    expect(userAvatarColors({ meta: { avatarColor: '', avatarBgColor: '#123' } })).toEqual({
      color: undefined,
      bgColor: '#123',
    })
    expect(userAvatarColors(undefined)).toEqual({ color: undefined, bgColor: undefined })
  })
})

describe('userAvatarPerson', () => {
  it('names a user, carries their picture and colours, and falls back through handle and email', () => {
    const p = userAvatarPerson('/api/system', {
      userID: '7',
      name: 'Ana Bell',
      meta: { avatarID: '42', avatarKind: 'avatar', avatarColor: '#fff' },
    })
    expect(p).toEqual({
      id: '7',
      name: 'Ana Bell',
      src: '/api/system/attachment/avatar/42/original/profile-photo-avatar',
      color: '#fff',
      bgColor: undefined,
    })
    expect(userDisplayName({ userID: '7', handle: 'ana', email: 'a@x.y' })).toBe('ana')
    expect(userDisplayName({ userID: '7', email: 'a@x.y' })).toBe('a@x.y')
    expect(userDisplayName({ userID: '7' })).toBe('7')
    expect(userDisplayName(undefined)).toBe('')
  })
})

describe('userAvatarPerson for someone hidden', () => {
  it('keeps only the given name and the flag', () => {
    const p = userAvatarPerson('/api', {
      userID: '9',
      name: 'Someone you cannot see',
      hidden: true,
      meta: { avatarID: '1', avatarKind: 'avatar', avatarColor: '#fff' },
    })
    expect(p).toEqual({ id: '9', name: 'Someone you cannot see', hidden: true })
  })
})
