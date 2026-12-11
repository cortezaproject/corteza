import { describe, expect, it } from 'vitest'
import {
  dayOf,
  fileSize,
  fileType,
  htmlToMarkdown,
  htmlToText,
  listNames,
  messagePreview,
  otherMemberIDs,
  mentionsReader,
  quoteExcerpt,
  readReceipts,
  readTimes,
  ownName,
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

  it("calls the reader's conversation with only themselves by its given name", () => {
    expect(
      roomTitle({ kind: 'direct', members: members('2') }, '2', find, 'Maja Kovač (you)'),
    ).toBe('Maja Kovač (you)')
  })
})

describe('ownName', () => {
  it('names the reader from the people read, else from their account', () => {
    expect(ownName('2', find)).toBe('Maja Kovač')
    expect(ownName('9', find, { userID: '9', name: 'Ana Horvat' })).toBe('Ana Horvat')
    expect(ownName('9', find)).toBe('')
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

  it('writes the chat set of Markdown, and headings and tables as typed', () => {
    expect(textToHTML('**b** _i_ ~~s~~ `c`')).toBe(
      '<p><strong>b</strong> <em>i</em> <s>s</s> <code>c</code></p>',
    )
    expect(textToHTML('```\na < b\n```')).toBe('<pre><code>a &lt; b\n</code></pre>')
    expect(textToHTML('> q\n\n- x\n- y')).toBe(
      '<blockquote><p>q</p></blockquote><ul><li>x</li><li>y</li></ul>',
    )
    expect(textToHTML('# Head')).toBe('<p># Head</p>')
  })

  it('links a picked name that starts with @ with one @, and edits it back the same', () => {
    const ht = { userID: '9', label: '@Human Test' }
    const html = textToHTML('hi @Human Test', [ht])
    const doc = new DOMParser().parseFromString(html, 'text/html')
    expect(doc.querySelector('span[data-id="9"]')?.textContent).toBe('@Human Test')
    expect(htmlToMarkdown(html)).toBe('hi @Human Test')
  })

  it('links addresses and picked names outside code only', () => {
    const ana = { userID: '42', label: 'Ana Bo' }
    const html = textToHTML('@Ana Bo see https://x.test/a_b_\n\n`@Ana Bo https://x.test`', [ana])
    const doc = new DOMParser().parseFromString(html, 'text/html')
    expect(doc.querySelectorAll('span[data-type="mention"]')).toHaveLength(1)
    expect(doc.querySelector('p span[data-id="42"]')?.textContent).toBe('@Ana Bo')
    expect(doc.querySelectorAll('a')).toHaveLength(1)
    expect(doc.querySelector('a')?.getAttribute('href')).toBe('https://x.test/a_b_')
    expect(doc.querySelector('code')?.textContent).toBe('@Ana Bo https://x.test')
  })
})

describe('htmlToMarkdown', () => {
  // TL;DR: editing starts from the Markdown that was typed, so saving it
  // unchanged stores the same message.
  it('reads a message back as Markdown that renders to it again', () => {
    const ana = { userID: '42', label: 'Ana' }
    const typed = [
      'one\ntwo\n\nthree <b>&</b>',
      'The error:\n\n```js\nconst a = `x` * 2\n\nreturn a\n```',
      '> Can we move it?\n> Thursday?\n\nYes, **Thursday**. Before then:\n\n- finish the `migrate` step\n- ~~re-run~~ done\n- update the _changelog_',
      '3. third\n4. fourth',
      'a [link](https://x.test/a) and https://x.test/b and @Ana',
      'literal *stars* and snake_case and _under_ and 2*3 and [x](y) and \\ and ~~no~~',
      '- one\n  - nested',
    ]
    for (const text of typed) {
      const html = textToHTML(text, [ana])
      expect(textToHTML(htmlToMarkdown(html), [ana]), text).toBe(html)
    }
    expect(htmlToMarkdown(textToHTML('plain words, nothing else'))).toBe(
      'plain words, nothing else',
    )
    expect(htmlToMarkdown(textToHTML('@Ana hi', [ana]))).toBe('@Ana hi')
    expect(htmlToMarkdown('')).toBe('')
  })

  it('keeps text that reads as Markdown literal in a message written before it', () => {
    const old = '<p>* not a list<br>1. not one either<br>a *b* c</p>'
    const doc = new DOMParser().parseFromString(textToHTML(htmlToMarkdown(old)), 'text/html')
    expect(doc.querySelector('ul, ol, em')).toBe(null)
    expect(doc.body.textContent).toBe('* not a list1. not one eithera *b* c')
  })
})

describe('htmlToText', () => {
  it('gives back the text of a message', () => {
    expect(htmlToText('<p>one<br>two</p><p>three &lt;b&gt;</p>')).toBe('one\ntwo\n\nthree <b>')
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

describe('readTimes', () => {
  it('gives when each person last read, and nothing for one with no time', () => {
    const room = {
      members: [
        { userID: '2', lastReadAt: '2026-11-21T10:52:00Z' },
        { userID: '3', lastReadSeq: 4 },
      ],
    }
    expect(readTimes(room)).toEqual({ '2': '2026-11-21T10:52:00Z' })
    expect(readTimes(null)).toEqual({})
  })
})

describe('readReceipts', () => {
  const sent = (seq: number, over = {}) => ({ messageID: `m${seq}`, seq, ...over })
  const messages = [sent(3), sent(4), sent(6)]
  const reader = (userID: string, lastReadSeq: number, over = {}) => ({
    userID,
    lastReadSeq,
    ...over,
  })

  it('puts each person at the newest message they have read up to', () => {
    const room = {
      readReceipts: true,
      members: [reader('1', 6), reader('2', 5), reader('3', 4), reader('4', 9)],
    }
    expect(readReceipts(room, messages, '1')).toEqual({ m4: ['2', '3'], m6: ['4'] })
  })

  it('leaves out the reader, people no longer active, and places older than what is held', () => {
    const room = {
      readReceipts: true,
      members: [reader('1', 6), reader('2', 6, { inactive: true }), reader('3', 2), reader('5', 0)],
    }
    expect(readReceipts(room, messages, '1')).toEqual({})
  })

  it('skips a message still being sent or not sent', () => {
    const room = { readReceipts: true, members: [reader('2', 9)] }
    const held = [
      sent(3),
      { messageID: 'p', pending: true },
      sent(0, { messageID: 'f', failed: true }),
    ]
    expect(readReceipts(room, held, '1')).toEqual({ m3: ['2'] })
  })

  it('shows nothing in a room that hides receipts', () => {
    const room = { readReceipts: false, members: [reader('2', 6)] }
    expect(readReceipts(room, messages, '1')).toEqual({})
  })
})

describe('quoteExcerpt', () => {
  it("says the original's text, its files, or nothing once deleted", () => {
    expect(quoteExcerpt({ body: '<p>Draft is <b>up</b></p><p>Look</p>' })).toBe('Draft is up Look')
    expect(quoteExcerpt({ body: '', attachments: 2 }, n => `${n} files`)).toBe('📎 2 files')
    expect(quoteExcerpt({ body: '<p>gone</p>', deleted: true })).toBe('')
  })

  it("reads an assistant's Markdown as text", () => {
    expect(quoteExcerpt({ assistant: '@Human', body: '**Plan**: see [the doc](/x) `now`' })).toBe(
      'Plan: see the doc now',
    )
    expect(quoteExcerpt({ assistant: '@Human', body: '<p>Hey! I am <b>here</b></p>' })).toBe(
      'Hey! I am here',
    )
  })

  it('cuts a long text at a word', () => {
    const long = '<p>' + 'word '.repeat(60) + '</p>'
    const out = quoteExcerpt({ body: long }, undefined, 22)
    expect(out).toBe('word word word word…')
  })
})

describe('mentionsReader and replies', () => {
  it("calls on the reader in a reply to their message, not to an assistant's answer", () => {
    expect(
      mentionsReader({ createdBy: '2', body: '<p>ok</p>', quote: { createdBy: '1' } }, '1'),
    ).toBe(true)
    expect(
      mentionsReader(
        { createdBy: '2', body: '<p>ok</p>', quote: { createdBy: '1', assistant: '@Human' } },
        '1',
      ),
    ).toBe(false)
    expect(
      mentionsReader({ createdBy: '2', body: '<p>ok</p>', quote: { createdBy: '3' } }, '1'),
    ).toBe(false)
    expect(
      mentionsReader({ createdBy: '1', body: '<p>ok</p>', quote: { createdBy: '1' } }, '1'),
    ).toBe(false)
  })
})
