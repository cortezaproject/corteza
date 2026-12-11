import { describe, expect, it } from 'vitest'
import {
  decorateMentions,
  insertMention,
  linkMentions,
  matchMentions,
  mentionAvatarOf,
  mentionChip,
  mentionIDs,
  mentionPicks,
  mentionQueryAt,
  mentionText,
} from './mentions'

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
  it("draws the user's picture and the name, without the stored @", () => {
    const out = decorateMentions(`<p>hi ${chip('1', 'Ann Lee')}</p>`, () => ({
      src: '/api/system/attachment/avatar/42/original/profile-photo-avatar',
      initials: 'AL',
    }))
    expect(out).toBe(
      '<p>hi <span data-type="mention" class="mention" data-id="1" data-label="Ann Lee" data-mention-suggestion-char="@"><img src="/api/system/attachment/avatar/42/original/profile-photo-avatar" alt="" class="mention-avatar" aria-hidden="true">Ann Lee</span></p>',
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

  it('draws a name that starts with @ with that one @, and an old @@ chip with one', () => {
    const face = () => ({ initials: 'HT' })
    const name = (html: string) =>
      new DOMParser().parseFromString(html, 'text/html').querySelector('.mention')!.textContent
    expect(name(decorateMentions(chip('1', '@Human Test'), face))).toBe('HT@Human Test')
    const old = '<span data-type="mention" class="mention" data-id="1">@@Human Test</span>'
    expect(name(decorateMentions(old, face))).toBe('HT@Human Test')
  })

  it('draws an icon on a square tile, taking only class lists', () => {
    const out = decorateMentions(chip('0', 'room'), () => ({
      initials: '',
      icon: 'pi pi-flag',
      tone: 'bg-amber-100 text-amber-700',
      square: true,
    }))
    const avatar = new DOMParser()
      .parseFromString(out, 'text/html')
      .querySelector('.mention-avatar')!
    expect(avatar.className).toBe('mention-avatar is-square bg-amber-100 text-amber-700')
    expect(avatar.querySelector('i')!.className).toBe('pi pi-flag')
    const bad = decorateMentions(chip('0', 'room'), () => ({
      initials: 'R',
      icon: 'x" onclick="alert(1)',
      tone: '<b>',
    }))
    const plain = new DOMParser()
      .parseFromString(bad, 'text/html')
      .querySelector('.mention-avatar')!
    expect(plain.className).toBe('mention-avatar')
    expect(plain.textContent).toBe('R')
  })

  it('leaves a chip alone for a user it cannot picture, and text without mentions untouched', () => {
    expect(decorateMentions(chip('1', 'Ann'), () => null)).toBe(chip('1', 'Ann'))
    expect(decorateMentions('<p>plain <b>text</b></p>', () => ({ initials: 'X' }))).toBe(
      '<p>plain <b>text</b></p>',
    )
  })
})

describe('mentionText', () => {
  it('writes one @ before a name, none more when the name has its own', () => {
    expect(mentionText('Ann')).toBe('@Ann')
    expect(mentionText('@Human Test')).toBe('@Human Test')
  })

  it('stores, inserts and links a name that starts with @ with one @', () => {
    const pick = { userID: '1', label: '@Human Test' }
    expect(insertMention('hi @Hum', 3, 7, '@Human Test').text).toBe('hi @Human Test ')
    expect(mentionChip(pick)).toContain('>@Human Test</span>')
    expect(linkMentions('hi @Human Test', [pick])).toBe(`hi ${mentionChip(pick)}`)
    expect(linkMentions('hi @@Human Test', [pick])).toBe(`hi @${mentionChip(pick)}`)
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

describe('typing a mention in a plain-text box', () => {
  it('finds the @word the caret ends', () => {
    expect(mentionQueryAt('hi @an', 6)).toEqual({ start: 3, query: 'an' })
    expect(mentionQueryAt('@', 1)).toEqual({ start: 0, query: '' })
    expect(mentionQueryAt('(@bo', 4)).toEqual({ start: 1, query: 'bo' })
    expect(mentionQueryAt('mail me@ana', 11)).toBeNull()
    expect(mentionQueryAt('hi @an and', 10)).toBeNull()
    expect(mentionQueryAt('hi @ana', 5)).toEqual({ start: 3, query: 'a' })
  })

  it('puts the picked name in place of the @word', () => {
    expect(insertMention('hi @an', 3, 6, 'Ana Novak')).toEqual({
      text: 'hi @Ana Novak ',
      caret: 14,
    })
    expect(insertMention('hi @an there', 3, 6, 'Ana')).toEqual({
      text: 'hi @Ana there',
      caret: 7,
    })
  })

  it('matches a word of the name or handle', () => {
    const people = [
      { label: 'Ana Novak', handle: 'ana' },
      { label: 'Bor Kos', handle: 'bkos' },
      { label: 'room' },
    ]
    expect(matchMentions(people, 'nov').map(p => p.label)).toEqual(['Ana Novak'])
    expect(matchMentions(people, 'BK').map(p => p.label)).toEqual(['Bor Kos'])
    expect(matchMentions(people, 'ro').map(p => p.label)).toEqual(['room'])
    expect(matchMentions(people, '')).toHaveLength(3)
    expect(matchMentions(people, '', 2)).toHaveLength(2)
  })
})

describe('linkMentions', () => {
  const ana = { userID: '11', label: 'Ana' }
  const anaN = { userID: '12', label: 'Ana Novak' }

  it('makes each picked @name a chip the server keeps', () => {
    expect(linkMentions('hi @Ana!', [ana])).toBe(`hi ${chip('11', 'Ana')}!`)
    expect(linkMentions('@room go', [{ userID: '0', label: 'room' }])).toBe(
      `${chip('0', 'room')} go`,
    )
  })

  it('prefers the longest name and needs it to end at a word end', () => {
    expect(linkMentions('@Ana Novak and @Ana', [ana, anaN])).toBe(
      `${chip('12', 'Ana Novak')} and ${chip('11', 'Ana')}`,
    )
    expect(linkMentions('@Anabel', [ana])).toBe('@Anabel')
  })

  it('leaves a name that was changed after it was picked, and anything else', () => {
    expect(linkMentions('@Anna', [ana])).toBe('@Anna')
    expect(linkMentions('plain', [])).toBe('plain')
    expect(linkMentions('@x', [{ userID: 'x"><b', label: 'x' }])).toBe('@x')
  })

  it('keeps a name with markup in it escaped', () => {
    const odd = { userID: '7', label: 'A<b>"' }
    expect(linkMentions('@A&lt;b&gt;"', [odd])).toBe(
      `<span data-type="mention" class="mention" data-id="7" data-label="A&lt;b&gt;&quot;" data-mention-suggestion-char="@">@A&lt;b&gt;"</span>`,
    )
  })
})

describe('mentionPicks', () => {
  it('reads the mentions back as picks, each once', () => {
    expect(
      mentionPicks(`<p>${chip('11', 'Ana')} ${chip('0', 'room')} ${chip('11', 'Ana')}</p>`),
    ).toEqual([
      { userID: '11', label: 'Ana' },
      { userID: '0', label: 'room' },
    ])
    expect(mentionPicks('<p>none</p>')).toEqual([])
  })
})
