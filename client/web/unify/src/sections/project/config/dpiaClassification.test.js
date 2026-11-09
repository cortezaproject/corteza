import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  classify,
  duties,
  pick,
  optionsFor,
  progress,
  showsPreview,
  skipReason,
  STEPS,
} from './dpiaClassification'
// The cases the server's copy of the rules is tested with.
import CASES from '../../../../../../../server/system/types/testdata/dpia_classification_cases.json'

const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const L = locale.console.dpia.classification

const PD = { pdCats: ['identity'] }
const REQUIRED = { ...PD, mand: ['none'], list: 'no', crit: ['3', '8'] }

describe('classify', () => {
  it.each(CASES.map(c => [c.name, c]))('%s', (_, c) => {
    expect(classify(c.answers).result).toBe(c.result)
  })

  it('is out of scope when no personal data is processed, whatever else is stored', () => {
    expect(classify({ pdCats: ['none'], mand: ['a'] })).toMatchObject({
      result: 'out-of-scope',
      basis: { key: 'outOfScope' },
    })
  })

  it('requires a DPIA for a mandatory case, a listed processing or two criteria', () => {
    expect(classify({ ...PD, mand: ['a', 'c'] })).toMatchObject({
      result: 'required',
      basis: { key: 'mandatory', args: { cases: 'a, c' } },
    })
    expect(classify({ ...PD, mand: ['none'], list: 'yes' })).toMatchObject({
      result: 'required',
      basis: { key: 'listed' },
    })
    expect(classify(REQUIRED)).toMatchObject({
      result: 'required',
      basis: { key: 'criteria', args: { count: 2 } },
    })
  })

  it('takes any exemption under the criteria, and under a mandatory case only Art. 35(10) or a similar DPIA', () => {
    expect(classify({ ...REQUIRED, exempt: 'law' })).toMatchObject({
      result: 'exempt',
      basis: { key: 'law' },
    })
    expect(classify({ ...REQUIRED, exempt: 'none' }).result).toBe('required')
    const mandatory = { ...PD, mand: ['b'], list: 'no', crit: ['none'] }
    expect(classify({ ...mandatory, exempt: 'law' })).toMatchObject({
      result: 'exempt',
      basis: { key: 'law' },
    })
    expect(classify({ ...mandatory, exempt: 'similar' }).result).toBe('exempt')
    expect(classify({ ...mandatory, exempt: 'list5' }).result).toBe('required')
  })

  it('recommends one with a single criterion, and needs none without, once complete', () => {
    const one = { ...PD, mand: ['none'], list: 'no', crit: ['5'] }
    expect(classify(one).result).toBe('recommended')
    expect(classify({ ...one, crit: ['none'] }).result).toBe('not-required')
    expect(classify({ ...PD, mand: ['none'], crit: ['5'] }).result).toBe('')
    expect(classify({}).result).toBe('')
  })
})

describe('steps', () => {
  it('skips what earlier answers settle', () => {
    const out = { pdCats: ['none'] }
    for (const id of ['mand', 'list', 'crit', 'exempt'])
      expect(skipReason(id, out)).toBe('noPersonalData')
    expect(skipReason('exempt', { ...PD, mand: ['a'] })).toBe('')
    expect(skipReason('exempt', { ...PD, list: 'yes' })).toBe('')
    expect(skipReason('exempt', { ...PD, crit: ['1'] })).toBe('notRequired')
    expect(skipReason('exempt', REQUIRED)).toBe('')
    expect(skipReason('pdCats', out)).toBe('')
  })

  it('previews the exemptions it skips while personal data is processed', () => {
    expect(showsPreview('exempt', { ...PD, crit: ['1'] })).toBe(true)
    expect(showsPreview('exempt', { ...PD, mand: ['a'] })).toBe(false)
    expect(showsPreview('exempt', { pdCats: ['none'] })).toBe(false)
    expect(showsPreview('exempt', REQUIRED)).toBe(false)
    expect(showsPreview('crit', { pdCats: ['none'] })).toBe(false)
  })

  it("narrows the exemptions under a mandatory case or the authority's list", () => {
    const exempt = STEPS.find(s => s.id === 'exempt')
    expect(optionsFor(exempt, { ...PD, mand: ['a'] })).toEqual(['law', 'similar', 'none'])
    expect(optionsFor(exempt, { ...PD, mand: ['none'], list: 'yes' })).toEqual([
      'law',
      'similar',
      'none',
    ])
    expect(optionsFor(exempt, REQUIRED)).toEqual(['list5', 'law', 'similar', 'none'])
    expect(progress({ ...PD, mand: ['a'], list: 'no', crit: ['none'] }).complete).toBe(false)
  })

  it('counts only the steps that apply', () => {
    expect(progress({})).toEqual({ live: 4, done: 0, complete: false })
    expect(progress({ pdCats: ['none'] })).toEqual({ live: 1, done: 1, complete: true })
    expect(progress(REQUIRED)).toEqual({ live: 5, done: 4, complete: false })
  })

  it('clears a single choice picked again and keeps "none" on its own', () => {
    expect(pick({ list: 'yes' }, 'list', 'yes').list).toBeUndefined()
    expect(pick({ list: 'yes' }, 'list', 'no').list).toBe('no')
    expect(pick({ pdCats: ['identity', 'ids'] }, 'pdCats', 'none').pdCats).toEqual(['none'])
    expect(pick({ pdCats: ['none'] }, 'pdCats', 'media').pdCats).toEqual(['media'])
    expect(pick({ crit: ['none'] }, 'crit', 'none').crit).toEqual([])
    expect(pick({ crit: ['1', '2'] }, 'crit', '1').crit).toEqual(['2'])
  })
})

describe('duties', () => {
  const keys = (c, agent) => duties(c, agent).map(d => d.key)

  it('lists what Art. 35(7) asks for, and the FRIA reuse only with an agent', () => {
    expect(keys(REQUIRED)).toEqual([
      'describe',
      'necessity',
      'risks',
      'measures',
      'dpoAdvice',
      'subjectViews',
      'review',
      'priorConsultation',
    ])
    expect(keys(REQUIRED, true)).toContain('friaReuse')
  })

  it('follows an exemption, a recommendation and no requirement', () => {
    expect(keys({ ...REQUIRED, exempt: 'similar' })).toEqual([
      'documentExemption',
      'recordOfProcessing',
    ])
    const one = { ...PD, mand: ['none'], list: 'no', crit: ['5'] }
    expect(keys(one)).toEqual(['documentDecision', 'considerDpia', 'reassess'])
    expect(keys({ ...one, crit: ['none'] })).toEqual(['recordOfProcessing', 'reassess'])
  })

  it('has none out of scope or before a result', () => {
    expect(keys({ pdCats: ['none'], mand: ['a'] }, true)).toEqual([])
    expect(keys({}, true)).toEqual([])
  })
})

describe('wording', () => {
  it('names every step, option, detail, skip, result, basis and duty', () => {
    for (const s of STEPS) {
      expect(L.steps[s.id].title).toBeTruthy()
      expect(L.steps[s.id].hint).toBeTruthy()
      for (const o of s.options) expect(L.steps[s.id].options[o]).toBeTruthy()
      for (const o of s.details || []) expect(L.steps[s.id].details[o]).toBeTruthy()
    }
    for (const k of ['noPersonalData', 'notRequired']) expect(L.skip[k]).toBeTruthy()
    for (const r of ['out-of-scope', 'exempt', 'required', 'recommended', 'not-required']) {
      expect(L.results[r]).toBeTruthy()
      expect(L.short[r]).toBeTruthy()
      expect(L.summaries[r]).toBeTruthy()
    }
    const samples = [
      { pdCats: ['none'] },
      { ...REQUIRED, exempt: 'list5' },
      { ...REQUIRED, exempt: 'law' },
      { ...REQUIRED, exempt: 'similar' },
      { ...PD, mand: ['a'] },
      { ...PD, list: 'yes' },
      REQUIRED,
      { ...PD, mand: ['none'], list: 'no', crit: ['none'] },
    ]
    for (const c of samples) {
      expect(L.basis[classify(c).basis.key]).toBeTruthy()
      for (const d of duties(c, true)) expect(L.duties[d.key]).toBeTruthy()
    }
  })
})
