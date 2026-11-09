import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  APPLIES_FROM,
  classify,
  duties,
  notYetInForce,
  pick,
  progress,
  skipReason,
  STEPS,
} from './aiClassification'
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

  const annex3 = {
    ai: 'yes',
    excl: 'no',
    prohib: ['none'],
    annex1: 'no',
    annex3: '4',
    profiling: 'yes',
  }
  const keys = c => duties(c).map(d => d.key)

  it('lists a provider’s and a deployer’s duties until the role narrows them', () => {
    const both = keys(annex3)
    expect(both).toContain('riskManagement')
    expect(both).toContain('fria')
    const deployer = keys({ ...annex3, role: 'deployer' })
    expect(deployer).not.toContain('riskManagement')
    expect(deployer).toContain('fria')
  })

  it('cites the provider’s articles for providers and Art. 26 for deployers', () => {
    const provider = keys({ ...annex3, role: 'provider' })
    expect(provider).toContain('humanOversight')
    expect(provider).toContain('postMarket')
    expect(provider).not.toContain('assignOversight')
    const deployer = duties({ ...annex3, role: 'deployer' })
    expect(deployer.map(d => d.key)).not.toContain('humanOversight')
    expect(deployer.map(d => d.key)).not.toContain('postMarket')
    expect(deployer.find(d => d.key === 'assignOversight').ref).toBe('Art. 26(2)')
    expect(deployer.find(d => d.key === 'reportToProvider').ref).toBe('Art. 26(5)')
    expect(deployer.find(d => d.key === 'informAffected').ref).toBe('Art. 26(11)')
    expect(deployer.find(d => d.key === 'registerUse').ref).toBe('Art. 49(3)')
  })

  it('registers Annex III systems in the EU database, point 2 nationally, Annex I not at all', () => {
    expect(keys(annex3)).toContain('registration')
    expect(keys(annex3)).not.toContain('registerNational')
    const point2 = keys({ ...annex3, annex3: '2' })
    expect(point2).toContain('registerNational')
    expect(point2).not.toContain('registration')
    expect(point2).not.toContain('fria')
    expect(point2).not.toContain('registerUse')
    const annex1 = keys(high)
    for (const k of ['registration', 'registerNational', 'registerUse', 'fria', 'informAffected'])
      expect(annex1).not.toContain(k)
  })

  it('dates the high-risk duties by annex, and the new prohibitions', () => {
    expect(duties(annex3).find(d => d.key === 'riskManagement').from).toBe(APPLIES_FROM.annex3)
    expect(duties(high).find(d => d.key === 'riskManagement').from).toBe(APPLIES_FROM.annex1)
    expect(duties({ ...annex3, transp: ['1'] }).find(d => d.key === 'informInteraction').from).toBe(
      undefined,
    )
    expect(duties({ ai: 'yes', prohib: ['ba'] }).find(d => d.key === 'stopUse').from).toBe(
      APPLIES_FROM.newProhibitions,
    )
    expect(duties({ ai: 'yes', prohib: ['ba', 'c'] }).find(d => d.key === 'stopUse').from).toBe(
      undefined,
    )
    const d = duties(annex3).find(x => x.key === 'riskManagement')
    expect(notYetInForce(d, new Date('2026-11-09'))).toBe(true)
    expect(notYetInForce(d, new Date('2027-12-03'))).toBe(false)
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

describe('wording', () => {
  const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
  const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
  const L = locale.console.aiSystems.classification

  it('names every option and every duty the rules can list', () => {
    for (const s of STEPS) for (const o of s.options) expect(L.steps[s.id].options[o]).toBeTruthy()
    const base = { ai: 'yes', excl: 'no', prohib: ['none'], transp: ['1', '2', '3', '4'] }
    const answers = [
      { ai: 'yes', prohib: ['a'] },
      { ...base, annex1: 'yes' },
      { ...base, annex1: 'no', annex3: '4', profiling: 'yes' },
      { ...base, annex1: 'no', annex3: '2', profiling: 'yes' },
      { ...base, annex1: 'no', annex3: '4', profiling: 'no', derog: 'a' },
      { ...base, annex1: 'no', annex3: 'none', role: 'both' },
    ]
    for (const c of answers) for (const d of duties(c)) expect(L.duties[d.key], d.key).toBeTruthy()
    expect(L.from).toContain('{date}')
  })
})
