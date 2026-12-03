import { describe, expect, it } from 'vitest'
import { isHidden, listedName, namedLine, personName, withNames } from './people'

const users = { 9: { name: 'Ada Admin' } }
const userOf = id => users[id] || null
const HIDDEN = 'Someone you cannot see'

describe('people the reader may not see', () => {
  it('names someone the reader can see', () => {
    expect(personName('9', userOf)).toBe('Ada Admin')
    expect(personName(9, userOf)).toBe('Ada Admin')
    expect(listedName('9', userOf, HIDDEN)).toBe('Ada Admin')
    expect(namedLine('by', 'byNobody', '9', userOf)).toEqual({ key: 'by', name: 'Ada Admin' })
  })

  it('never shows the ID of someone the reader cannot see', () => {
    expect(personName('525288946919014401', userOf)).toBe('')
    expect(personName('42', () => ({ id: '42', name: '42' }))).toBe('')
    expect(listedName('525288946919014401', userOf, HIDDEN)).toBe(HIDDEN)
    expect(namedLine('by', 'byNobody', '525288946919014401', userOf)).toEqual({
      key: 'byNobody',
      name: '',
    })
  })

  it('names nobody for no ID', () => {
    for (const id of ['', '0', 0, null, undefined]) expect(personName(id, userOf)).toBe('')
  })

  it('marks people listed without a name the reader can see', () => {
    const listed = withNames(
      [
        { id: '9', name: 'Ada Admin' },
        { id: '7', name: '', hidden: true },
        { id: '8', name: '8' },
      ],
      HIDDEN,
    )
    expect(listed.map(p => [p.name, !!p.hidden])).toEqual([
      ['Ada Admin', false],
      [HIDDEN, true],
      [HIDDEN, true],
    ])
  })

  it('says who is drawn as a ?', () => {
    expect(isHidden('9', userOf)).toBe(false)
    expect(isHidden('525288946919014401', userOf)).toBe(true)
    expect(isHidden('', userOf)).toBe(false)
    expect(isHidden('0', userOf)).toBe(false)
  })
})
