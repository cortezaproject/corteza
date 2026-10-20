import { describe, expect, it } from 'vitest'
import { decorateMentions, mentionAvatarOf, mentionIDs } from './mentions'

const chip = (id: string, label: string) =>
  `<span data-type="mention" class="mention" data-id="${id}" data-label="${label}" data-mention-suggestion-char="@">@${label}</span>`

describe('mentionIDs', () => {
  it('names each mentioned user once and nothing else', () => {
    expect(
      mentionIDs(`<p>${chip('1', 'Ann')} and ${chip('2', 'Bo')} and ${chip('1', 'Ann')}</p>`),
    ).toEqual(['1', '2'])
    expect(mentionIDs('<p><span data-id="9">not a mention</span></p>')).toEqual([])
    expect(mentionIDs('')).toEqual([])
  })
})

describe('decorateMentions', () => {
  it("puts the user's picture in front of the name", () => {
    const out = decorateMentions(`<p>hi ${chip('1', 'Ann Lee')}</p>`, () => ({
      src: '/api/system/attachment/avatar/42/original/profile-photo-avatar',
      initials: 'AL',
    }))
    expect(out).toBe(
      '<p>hi <span data-type="mention" class="mention" data-id="1" data-label="Ann Lee" data-mention-suggestion-char="@"><img src="/api/system/attachment/avatar/42/original/profile-photo-avatar" alt="" class="mention-avatar">@Ann Lee</span></p>',
    )
  })

  it('draws initials in the colours the user picked, taking only hex colours', () => {
    const out = decorateMentions(chip('1', 'Ann'), () => ({
      initials: 'AL',
      color: '#fff',
      bgColor: 'url(javascript:alert(1))',
    }))
    const avatar = new DOMParser()
      .parseFromString(out, 'text/html')
      .querySelector('.mention-avatar')!
    expect(avatar.tagName).toBe('SPAN')
    expect(avatar.textContent).toBe('AL')
    expect(avatar.getAttribute('style')).toBe('color: rgb(255, 255, 255);')
  })

  it('leaves a chip alone for a user it cannot picture, and text without mentions untouched', () => {
    expect(decorateMentions(chip('1', 'Ann'), () => null)).toBe(chip('1', 'Ann'))
    expect(decorateMentions('<p>plain <b>text</b></p>', () => ({ initials: 'X' }))).toBe(
      '<p>plain <b>text</b></p>',
    )
  })
})

describe('mentionAvatarOf', () => {
  it("builds the chip's avatar from a user", () => {
    expect(
      mentionAvatarOf('/api/system', {
        userID: '1',
        name: 'Ann Lee',
        meta: { avatarID: '42', avatarKind: 'avatar', avatarColor: '#fff' },
      }),
    ).toEqual({
      src: '/api/system/attachment/avatar/42/original/profile-photo-avatar',
      initials: 'AL',
      color: '#fff',
      bgColor: undefined,
    })
    expect(mentionAvatarOf('/api/system', { userID: '1', handle: 'ann' }).initials).toBe('AN')
  })
})
