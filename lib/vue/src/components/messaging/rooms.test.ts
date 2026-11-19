import { describe, expect, it } from 'vitest'
import {
  dayOf,
  fileSize,
  fileType,
  htmlToText,
  listNames,
  messagePreview,
  otherMemberIDs,
  roomTitle,
  textToHTML,
} from './rooms'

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
    expect(roomTitle(room, '1', find, '', 'en')).toBe('Maja Kovač and luka')
    expect(roomTitle(room, '1', find, '', 'de')).toBe('Maja Kovač und luka')
    const gone = {
      kind: 'direct',
      members: [{ userID: '1' }, { userID: '99', inactive: true, name: 'Bor Novak' }],
    }
    expect(roomTitle(gone, '1', find, 'Only you')).toBe('Bor Novak')
  })

  it('says so when nobody else is left in a private conversation', () => {
    expect(roomTitle({ kind: 'direct', members: members('1') }, '1', find, 'Only you')).toBe(
      'Only you',
    )
  })
})

describe('listNames', () => {
  it("lists names in the reader's language", () => {
    expect(listNames(['Ana', 'Maja', 'Luka'], 'en')).toBe('Ana, Maja, and Luka')
    expect(listNames(['Ana'], 'en')).toBe('Ana')
  })

  it('joins with commas where the browser cannot list', () => {
    const ListFormat = Intl.ListFormat
    ;(Intl as any).ListFormat = undefined
    try {
      expect(listNames(['Ana', 'Maja'], 'en')).toBe('Ana, Maja')
    } finally {
      ;(Intl as any).ListFormat = ListFormat
    }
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

describe('files in the list and the thread', () => {
  const files = (...names: string[]) =>
    names.map((name, i) => ({ attachmentID: String(i + 1), name }))

  it('reads a files-only message by its file, or by how many', () => {
    expect(messagePreview({ body: '', meta: { attachments: files('offer.pdf') } })).toBe(
      '📎 offer.pdf',
    )
    expect(
      messagePreview(
        { body: '', meta: { attachments: files('a.png', 'b.png', 'c.pdf') } },
        n => `${n} files`,
      ),
    ).toBe('📎 3 files')
    // text comes first when there is some
    expect(messagePreview({ body: '<p>Notes</p>', meta: { attachments: files('a.pdf') } })).toBe(
      'Notes',
    )
  })

  it("tags a file by its extension, else by its type, else in the reader's word for a file", () => {
    expect(fileType('release-notes-v4.pdf')).toBe('PDF')
    expect(fileType('photo.JPEG')).toBe('JPEG')
    expect(fileType('README', 'text/plain')).toBe('PLAIN')
    expect(fileType('blob', 'application/octet-stream', 'Datei')).toBe('Datei')
  })

  it('gives a file its size in short units', () => {
    expect(fileSize(40)).toBe('40 B')
    expect(fileSize(840_000)).toBe('840 kB')
    expect(fileSize(1_234_567)).toBe('1.2 MB')
  })
})
