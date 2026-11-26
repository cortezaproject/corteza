import { describe, expect, it } from 'vitest'
import { emojiQueryAt, insertEmoji, isEmojiOnly, loadEmojiData, matchEmoji } from './emoji'

const list = [
  { emoji: '😄', name: 'smile', shortcodes: ['smile'], tags: ['happy'] },
  { emoji: '👍', name: 'thumbs_up', shortcodes: ['thumbsup', '+1'], tags: ['ok'] },
  { emoji: '🙂', name: 'slightly_smiling_face', shortcodes: ['slightly_smiling_face'], tags: [] },
  { emoji: '😀', name: 'grinning', shortcodes: ['grinning'], tags: ['smile'] },
]

describe('emojiQueryAt', () => {
  it('reads a :word of two or more letters at a word start', () => {
    expect(emojiQueryAt(':sm', 3)).toEqual({ start: 0, query: 'sm' })
    expect(emojiQueryAt('hi (:thu', 8)).toEqual({ start: 4, query: 'thu' })
    expect(emojiQueryAt('hi :s', 5)).toBeNull()
    expect(emojiQueryAt('10:30', 5)).toBeNull()
    expect(emojiQueryAt('hi :smile ', 10)).toBeNull()
  })
})

describe('matchEmoji', () => {
  it('ranks shortcode starts, then shortcode words, then names, then tags', () => {
    expect(matchEmoji(list, 'smil').map(e => e.emoji)).toEqual(['😄', '🙂', '😀'])
    expect(matchEmoji(list, 'smil')[1].shortcode).toBe('slightly_smiling_face')
    expect(matchEmoji(list, 'ok').map(e => e.emoji)).toEqual(['👍'])
    expect(matchEmoji(list, 'sm', 1)).toHaveLength(1)
  })
})

describe('insertEmoji', () => {
  it('replaces the range and adds a space unless one follows', () => {
    expect(insertEmoji('hi :thu', 3, 7, '👍')).toEqual({ text: 'hi 👍 ', caret: 6 })
    expect(insertEmoji('hi :thu there', 3, 7, '👍')).toEqual({ text: 'hi 👍 there', caret: 5 })
    expect(insertEmoji('ab', 1, 1, '🎉', false)).toEqual({ text: 'a🎉b', caret: 3 })
  })
})

describe('isEmojiOnly', () => {
  it('holds for one to three emoji, a skin tone, flag or family counting as one', () => {
    expect(isEmojiOnly('👍')).toBe(true)
    expect(isEmojiOnly(' 👍🏽 🎉 ')).toBe(true)
    expect(isEmojiOnly('🎉🎉🎉')).toBe(true)
    expect(isEmojiOnly('👨‍👩‍👧🇸🇮❤️')).toBe(true)
  })
  it('fails for text, numbers, four emoji or nothing', () => {
    expect(isEmojiOnly('👍 ok')).toBe(false)
    expect(isEmojiOnly('🎉🎉🎉🎉')).toBe(false)
    expect(isEmojiOnly('1')).toBe(false)
    expect(isEmojiOnly('')).toBe(false)
    expect(isEmojiOnly('   ')).toBe(false)
  })
})

describe('loadEmojiData', () => {
  it('loads the emoji list once, however often it is asked', async () => {
    expect(loadEmojiData()).toBe(loadEmojiData())
    const list = await loadEmojiData()
    expect(list.length).toBeGreaterThan(1000)
    expect(list.find(e => e.name === 'rocket')?.emoji).toBe('🚀')
  })
})
