import { describe, it, expect } from 'vitest'
import { literalType, nextReturnName, returnRows } from './end-returns'

describe('end-returns', () => {
  it('returns a typed-in true or false as a Boolean and a plain number as a number', () => {
    expect(literalType('true')).toBe('Boolean')
    expect(literalType('false')).toBe('Boolean')
    expect(literalType('42')).toBe('Integer')
    expect(literalType('-3')).toBe('Integer')
    expect(literalType('2.5')).toBe('Float')
  })

  it('keeps anything else as text, a code with a leading zero included', () => {
    expect(literalType('0123')).toBe('String')
    expect(literalType('Q7f')).toBe('String')
    expect(literalType('True')).toBe('String')
    expect(literalType('')).toBe('String')
  })

  it('names a new row with the first name no row has', () => {
    expect(nextReturnName([])).toBe('value1')
    expect(nextReturnName([{ target: 'value1' }, { target: 'value3' }])).toBe('value2')
  })

  it('reads only the returned values from the arguments', () => {
    const rows = returnRows([
      { argumentName: 'returns', target: 'found' },
      { argumentName: 'other', target: 'x' },
    ])
    expect(rows.map(r => r.target)).toEqual(['found'])
  })
})
