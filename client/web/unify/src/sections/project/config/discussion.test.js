import { describe, expect, it } from 'vitest'
import { backlogTitle, mentionMatches, mentions, messageText } from './discussion'

describe('messageText', () => {
  it('keeps paragraphs apart and mentions as their label', () => {
    const html =
      '<p>Hi <span data-type="mention" data-id="12">@Ana</span>, the export</p><p>fails again<br>since 9:00</p>'
    expect(messageText(html)).toBe('Hi @Ana, the export\n\nfails again\nsince 9:00')
  })

  it('reads list items as lines and drops empty paragraphs', () => {
    expect(messageText('<ul><li><p>one</p></li><li><p>two</p></li></ul><p><br></p>')).toBe(
      'one\n\ntwo',
    )
  })

  it('reads nothing as nothing', () => {
    expect(messageText('')).toBe('')
    expect(messageText('plain words')).toBe('plain words')
  })
})

describe('backlogTitle', () => {
  it('is the first non-empty line', () => {
    expect(backlogTitle('\nRetry the export\n\nmore')).toBe('Retry the export')
  })

  it('is cut to a title length', () => {
    const title = backlogTitle('x'.repeat(200))
    expect(title).toHaveLength(120)
    expect(title.endsWith('…')).toBe(true)
  })
})

describe('mentions', () => {
  it('finds a user mentioned by ID', () => {
    const html = '<span data-type="mention" data-id="12">@Ana</span>'
    expect(mentions(html, '12')).toBe(true)
    expect(mentions(html, '1')).toBe(false)
    expect(mentions(html, '')).toBe(false)
  })
})

describe('mentionMatches', () => {
  const people = [
    { id: '1', label: 'Zoe' },
    { id: '2', label: 'Ana Bell' },
    { id: '3', label: 'Bob' },
  ]

  it('filters by name and sorts', () => {
    expect(mentionMatches(people, 'b').map(p => p.id)).toEqual(['2', '3'])
    expect(mentionMatches(people, '').map(p => p.id)).toEqual(['2', '3', '1'])
    expect(mentionMatches(people, '', 1)).toHaveLength(1)
  })
})
