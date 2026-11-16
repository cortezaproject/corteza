import { describe, expect, it } from 'vitest'
import { dayOf, htmlToText, messagePreview, otherMemberIDs, roomTitle, textToHTML } from './rooms'

const users: Record<string, any> = {
  '2': { userID: '2', name: 'Maja Kovač' },
  '3': { userID: '3', handle: 'luka' },
}
const find = (id: string) => users[id]
const members = (...ids: string[]) => ids.map(userID => ({ userID }))

describe('roomTitle', () => {
  it('calls a room by its name', () => {
    expect(roomTitle({ kind: 'room', name: 'Launch', members: members('1', '2') }, '1', find)).toBe(
      'Launch',
    )
  })

  it('calls a private conversation by the other people in it', () => {
    const room = { kind: 'direct', name: '', members: members('1', '2', '3') }
    expect(otherMemberIDs(room, '1')).toEqual(['2', '3'])
    expect(roomTitle(room, '1', find)).toBe('Maja Kovač, luka')
  })

  it('says so when nobody else is left in a private conversation', () => {
    expect(roomTitle({ kind: 'direct', members: members('1') }, '1', find, 'Only you')).toBe(
      'Only you',
    )
  })
})

describe('messagePreview', () => {
  it('reads rich text as one line of plain text', () => {
    expect(
      messagePreview({ body: '<p>Rate &amp; limit</p><p>rerun<br>at <strong>noon</strong></p>' }),
    ).toBe('Rate & limit rerun at noon')
    expect(messagePreview(undefined)).toBe('')
  })
})

describe('textToHTML', () => {
  it('writes what was typed as paragraphs and line breaks, markup as text', () => {
    expect(textToHTML(' one\ntwo\n\nthree ')).toBe('<p>one<br>two</p><p>three</p>')
    expect(textToHTML('<b>a</b> & b')).toBe('<p>&lt;b&gt;a&lt;/b&gt; &amp; b</p>')
  })
})

describe('htmlToText', () => {
  it('gives back what was typed for a message, so editing starts from it', () => {
    const typed = 'one\ntwo\n\nthree <b>&</b>'
    expect(htmlToText(textToHTML(typed))).toBe(typed)
    expect(htmlToText('<p><strong>bold</strong> word</p><ul><li>a</li><li>b</li></ul>')).toBe(
      'bold word\n\na\n\nb',
    )
    expect(htmlToText('')).toBe('')
  })
})

describe('dayOf', () => {
  it('tells today from yesterday from earlier', () => {
    const now = new Date('2026-11-16T12:00:00')
    expect(dayOf('2026-11-16T08:00:00', now)).toBe('today')
    expect(dayOf('2026-11-15T23:00:00', now)).toBe('yesterday')
    expect(dayOf('2026-11-01T08:00:00', now)).toBe('earlier')
  })
})
