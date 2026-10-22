import { describe, expect, it } from 'vitest'
import {
  aiProviderCounts,
  defaultAfter,
  defaultAiProviderID,
  permittedAiProviders,
  pickableProviders,
  toggleAiPermit,
} from './aiProviders'

const p = (id, name, extra = {}) => ({ llmProviderID: id, name, ...extra })

describe('aiProviders', () => {
  const list = [
    p('2', 'mistral', { permitted: true }),
    p('1', 'Claude', { permitted: true, default: true }),
    p('3', 'Gemini'),
  ]

  it('lists the permitted, by name', () => {
    expect(permittedAiProviders(list).map(x => x.name)).toEqual(['Claude', 'mistral'])
    expect(aiProviderCounts(list)).toEqual({ permitted: 2, total: 3 })
    expect(defaultAiProviderID(list)).toBe('1')
    expect(defaultAiProviderID([])).toBe('')
  })

  it('ticks and unticks, each once', () => {
    expect(toggleAiPermit(list, '3', true)).toEqual(['2', '1', '3'])
    expect(toggleAiPermit(list, '2', true)).toEqual(['2', '1'])
    expect(toggleAiPermit(list, '1', false)).toEqual(['2'])
  })

  it('keeps the default while it is permitted, else takes a sole permit', () => {
    expect(defaultAfter(['1', '2'], '1')).toBe('1')
    expect(defaultAfter(['2'], '1')).toBe('2')
    expect(defaultAfter(['2', '3'], '1')).toBe('')
    expect(defaultAfter([], '')).toBe('')
  })

  it('offers an agent picker only the permitted, plus the one an agent already runs on', () => {
    const all = [{ llmProviderID: '1' }, { llmProviderID: '2' }, { llmProviderID: '3' }]
    const permitted = permittedAiProviders(list)
    expect(pickableProviders(all, permitted).map(x => x.llmProviderID)).toEqual(['1', '2'])
    expect(pickableProviders(all, permitted, '3').map(x => x.llmProviderID)).toEqual([
      '1',
      '2',
      '3',
    ])
    expect(pickableProviders(all, [])).toEqual([])
  })
})
