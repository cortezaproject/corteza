import { describe, expect, it } from 'vitest'
import { classify, duties, pick, progress, skipReason } from './aiClassification'
// The cases the server's copy of the rules is tested with
// (server/system/types/project_ai_system_classification_test.go).
import CASES from '../../../../../../../server/system/types/testdata/ai_classification_cases.json'

describe('classify', () => {
  it.each(CASES.map(c => [c.name, c]))('%s', (_, c) => {
    expect(classify(c.answers).riskClass).toBe(c.riskClass)
  })

  it('names the article an Annex III result rests on', () => {
    const c = { ai: 'yes', prohib: ['none'], annex1: 'no', annex3: '4', profiling: 'yes' }
    expect(classify(c)).toMatchObject({ basis: 'Art. 6(2) · Annex III(4)', reason: 'profiles' })
  })
})

describe('steps', () => {
  it('skips what earlier answers settle', () => {
    expect(skipReason('excl', { ai: 'no' })).toBe('notAi')
    expect(skipReason('annex1', { ai: 'yes', prohib: ['a'] })).toBe('prohibited')
    expect(skipReason('annex3', { ai: 'yes', prohib: ['none'], annex1: 'yes' })).toBe('annex1')
    expect(skipReason('profiling', { ai: 'yes', prohib: ['none'], annex1: 'no' })).toBe(
      'annex3Only',
    )
    expect(
      skipReason('derog', {
        ai: 'yes',
        prohib: ['none'],
        annex1: 'no',
        annex3: '2',
        profiling: 'yes',
      }),
    ).toBe('profiles')
    expect(skipReason('ai', { ai: 'no' })).toBe('')
  })

  it('counts only the steps that apply', () => {
    expect(progress({})).toEqual({ live: 7, done: 0, complete: false })
    expect(progress({ ai: 'no' })).toEqual({ live: 1, done: 1, complete: true })
  })

  it('clears a single choice picked again and keeps "none" on its own', () => {
    expect(pick({ ai: 'yes' }, 'ai', 'yes').ai).toBeUndefined()
    expect(pick({ prohib: ['a'] }, 'prohib', 'none').prohib).toEqual(['none'])
    expect(pick({ prohib: ['none'] }, 'prohib', 'b').prohib).toEqual(['b'])
    expect(pick({ prohib: ['b'] }, 'prohib', 'b').prohib).toEqual([])
  })
})

describe('duties', () => {
  const high = { ai: 'yes', excl: 'no', prohib: ['none'], annex1: 'yes' }

  it('lists a provider’s and a deployer’s duties until the role narrows them', () => {
    const both = duties(high).map(d => d.key)
    expect(both).toContain('riskManagement')
    expect(both).toContain('fria')
    const deployer = duties({ ...high, role: 'deployer' }).map(d => d.key)
    expect(deployer).not.toContain('riskManagement')
    expect(deployer).toContain('fria')
  })

  it('has none before a result, and only stopping use when prohibited', () => {
    expect(duties({})).toEqual([])
    expect(duties({ ai: 'yes', prohib: ['c'] }).map(d => d.key)).toEqual(['stopUse', 'redesign'])
  })

  it('adds the transparency duties and AI literacy to a settled result', () => {
    const keys = duties({ ai: 'yes', transp: ['1', '2'], role: 'provider' }).map(d => d.key)
    expect(keys).toEqual(['informInteraction', 'markSynthetic', 'aiLiteracy', 'codesOfConduct'])
  })
})
