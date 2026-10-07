import { describe, expect, it } from 'vitest'
import { insertLink, prefixLines, wrapSelection } from './markdownEdit'

const pick = (text: string, start: number, end: number) => text.slice(start, end)

describe('wrapSelection', () => {
  it('wraps the selection and keeps it selected', () => {
    const e = wrapSelection('make this bold', 5, 9, '**', 'bold text')
    expect(e.text).toBe('make **this** bold')
    expect(pick(e.text, e.start, e.end)).toBe('this')
  })

  it('inserts and selects a placeholder when nothing is selected', () => {
    const e = wrapSelection('ab', 1, 1, '_', 'italic text')
    expect(e.text).toBe('a_italic text_b')
    expect(pick(e.text, e.start, e.end)).toBe('italic text')
  })

  it('unwraps a selection that is already wrapped, from inside or including the markers', () => {
    expect(wrapSelection('make **this** bold', 7, 11, '**', 'x').text).toBe('make this bold')
    const e = wrapSelection('make **this** bold', 5, 13, '**', 'x')
    expect(e.text).toBe('make this bold')
    expect(pick(e.text, e.start, e.end)).toBe('this')
  })
})

describe('prefixLines', () => {
  const bullet = () => '- '
  const BULLET = /^- /
  const numbered = (i: number) => `${i + 1}. `
  const LIST = /^(\d+\.|-) /

  it('prefixes every line the selection touches, skipping blank ones', () => {
    const text = 'intro\none\n\ntwo\nend'
    const e = prefixLines(text, text.indexOf('one') + 1, text.indexOf('two') + 1, bullet, BULLET)
    expect(e.text).toBe('intro\n- one\n\n- two\nend')
  })

  it('numbers the lines in order', () => {
    const e = prefixLines('a\nb\nc', 0, 5, numbered, LIST)
    expect(e.text).toBe('1. a\n2. b\n3. c')
  })

  it('takes the prefix off when every line already has it', () => {
    expect(prefixLines('- a\n- b', 0, 7, bullet, BULLET).text).toBe('a\nb')
  })

  it('turns bullets into numbered items without stacking the two', () => {
    expect(prefixLines('- a\n- b', 0, 7, numbered, /^\d+\. /, LIST).text).toBe('1. a\n2. b')
    expect(prefixLines('1. a\n2. b', 0, 9, bullet, BULLET, LIST).text).toBe('- a\n- b')
  })

  it('works on the line the cursor is in when nothing is selected', () => {
    const e = prefixLines('one\ntwo\nthree', 5, 5, () => '## ', /^#{1,6} /)
    expect(e.text).toBe('one\n## two\nthree')
  })
})

describe('insertLink', () => {
  it('makes the selection the link text and selects the URL', () => {
    const e = insertLink('see the guide here', 8, 13, 'link text')
    expect(e.text).toBe('see the [guide](https://) here')
    expect(pick(e.text, e.start, e.end)).toBe('https://')
  })

  it('inserts the label when nothing is selected', () => {
    expect(insertLink('ab', 1, 1, 'link text').text).toBe('a[link text](https://)b')
  })
})
