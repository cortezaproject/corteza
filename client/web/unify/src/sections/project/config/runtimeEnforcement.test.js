import { describe, expect, it } from 'vitest'
import {
  actionsFor,
  blankEnforcement,
  checkedEntries,
  duplicateOf,
  enforcementFromApi,
  enforcementMatches,
  enforcementPayload,
  enforcementSnapshot,
  hasChecks,
  isClassifierProvider,
  parsePatterns,
  parseTerms,
  tryPatterns,
} from './runtimeEnforcement'

const raw = {
  projectRuntimeEnforcementID: '71',
  title: 'Restricted advice',
  status: 'active',
  stage: 'output',
  kind: 'terms',
  action: 'rephrase',
  matching: 'exact',
  aiSystemID: '5',
  riskScenarioID: '0',
  resourceRef: 'corteza::system:chatbot/9',
  ownerID: '3',
  meta: {
    icon: 'pi pi-shield',
    color: 'teal',
    terms: ['legal advice', 'you should sue'],
    patterns: ['\\bINV-\\d+\\b'],
    detectors: ['card'],
    classifierProviderID: '12',
    classifierCategories: ['privacy'],
    revealTerm: true,
    source: 'file',
    fileName: 'advice.csv',
  },
  fires: 6,
  updatedAt: '2026-10-20T10:00:00Z',
}

describe('runtime enforcement records', () => {
  it('reads a row and writes it back as it was', () => {
    const e = enforcementFromApi(raw)
    expect(e).toMatchObject({
      id: '71',
      aiSystemID: '5',
      riskScenarioID: '',
      ownerID: '3',
      terms: ['legal advice', 'you should sue'],
      revealTerm: true,
      source: 'file',
      fires: 6,
    })
    expect(enforcementPayload(e)).toEqual({
      title: 'Restricted advice',
      status: 'active',
      stage: 'output',
      kind: 'terms',
      action: 'rephrase',
      matching: 'exact',
      aiSystemID: '5',
      riskScenarioID: '0',
      resourceRef: 'corteza::system:chatbot/9',
      ownerID: '3',
      terms: ['legal advice', 'you should sue'],
      patterns: ['\\bINV-\\d+\\b'],
      detectors: ['card'],
      classifierProviderID: '12',
      classifierCategories: ['privacy'],
      message: '',
      revealTerm: true,
      source: 'file',
      fileName: 'advice.csv',
      notes: '',
      icon: 'pi pi-shield',
      color: 'teal',
    })
  })

  it('opens clean: a row read back snapshots like the payload it came from', () => {
    const e = enforcementFromApi(raw)
    expect(enforcementSnapshot(enforcementFromApi(raw))).toBe(enforcementSnapshot(e))
  })

  it('drops the file name once the terms are typed', () => {
    const e = { ...enforcementFromApi(raw), source: 'text' }
    expect(enforcementPayload(e).fileName).toBe('')
  })

  it('duplicates as a draft that has never fired, with its own terms', () => {
    const e = enforcementFromApi(raw)
    const copy = duplicateOf(e, 'Restricted advice (copy)')
    expect(copy).toMatchObject({ id: '', status: 'draft', fires: 0, resourceRef: e.resourceRef })
    copy.terms.push('x')
    expect(e.terms).toHaveLength(2)
  })

  it('starts as a draft that blocks terms in the reply and matches stems', () => {
    expect(blankEnforcement()).toMatchObject({
      status: 'draft',
      stage: 'output',
      kind: 'terms',
      action: 'block',
      matching: 'stem',
    })
  })

  it('reads a row from before stages as a term check on the reply', () => {
    const { stage, kind, meta, ...old } = raw
    const e = enforcementFromApi({ ...old, meta: { terms: meta.terms } })
    expect(e).toMatchObject({ stage: 'output', kind: 'terms', patterns: [], detectors: [] })
    expect(e.classifierProviderID).toBe('')
    expect(enforcementPayload(e).classifierProviderID).toBe('0')
  })

  it('duplicates every kind of check as its own copy', () => {
    const copy = duplicateOf(enforcementFromApi(raw), 'copy')
    copy.patterns.push('x')
    copy.detectors.push('email')
    copy.classifierCategories.push('hate')
    const e = enforcementFromApi(raw)
    expect(e.patterns).toHaveLength(1)
    expect(e.detectors).toEqual(['card'])
    expect(e.classifierCategories).toEqual(['privacy'])
  })
})

describe('actionsFor', () => {
  it('rephrases only a reply', () => {
    expect(actionsFor('output', 'terms')).toEqual(['block', 'rephrase', 'redact', 'flag'])
    expect(actionsFor('input', 'terms')).toEqual(['block', 'redact', 'flag'])
  })

  it('has nothing to mask in a tool call or a classifier verdict', () => {
    expect(actionsFor('toolCall', 'pii')).toEqual(['block', 'flag'])
    expect(actionsFor('toolResult', 'classifier')).toEqual(['block', 'flag'])
    expect(actionsFor('output', 'classifier')).toEqual(['block', 'rephrase', 'flag'])
  })
})

describe('hasChecks', () => {
  const base = blankEnforcement()

  it('needs what each kind looks for', () => {
    expect(hasChecks({ ...base, terms: ['x'] })).toBe(true)
    expect(hasChecks({ ...base, kind: 'regex', terms: ['x'] })).toBe(false)
    expect(hasChecks({ ...base, kind: 'regex', patterns: ['x'] })).toBe(true)
    expect(hasChecks({ ...base, kind: 'pii', detectors: ['iban'] })).toBe(true)
  })

  it('needs only a provider for a classifier, any unsafe verdict counting', () => {
    expect(hasChecks({ ...base, kind: 'classifier' })).toBe(false)
    expect(hasChecks({ ...base, kind: 'classifier', classifierProviderID: '12' })).toBe(true)
  })
})

describe('patterns', () => {
  it('splits on lines only, keeping commas inside an expression', () => {
    expect(parsePatterns(' a{1,3}\n\na{1,3}\n b;c ')).toEqual(['a{1,3}', 'b;c'])
  })

  it('tries each pattern on a sample, (?i) as case-insensitive', () => {
    expect(
      tryPatterns(['INV-\\d+', '(?i)secret', '(unclosed'], 'see inv-1 and INV-22, SECRET'),
    ).toEqual([
      { pattern: 'INV-\\d+', invalid: false, matches: ['INV-22'] },
      { pattern: '(?i)secret', invalid: false, matches: ['SECRET'] },
      { pattern: '(unclosed', invalid: true, matches: [] },
    ])
  })
})

describe('isClassifierProvider', () => {
  it('is a provider set up as a Llama Guard', () => {
    expect(isClassifierProvider({ config: { guard: { provider: 'llama-guard' } } })).toBe(true)
    expect(isClassifierProvider({ config: { guard: { provider: 'openai' } } })).toBe(false)
    expect(isClassifierProvider({ config: {} })).toBe(false)
  })
})

describe('parseTerms', () => {
  it('splits on lines, commas and semicolons and drops blanks and repeats', () => {
    expect(parseTerms('date of birth\n home address ,NHS number;; Date of Birth\n\n')).toEqual([
      'date of birth',
      'home address',
      'NHS number',
    ])
  })
})

describe('checkedEntries', () => {
  it('keeps the agents and chatbots of an AI system', () => {
    const system = {
      entries: [
        'corteza::system:agent/8',
        'corteza::compose:module/4',
        'corteza::system:chatbot/9',
      ],
    }
    expect(checkedEntries(system)).toEqual([
      { ref: 'corteza::system:agent/8', kind: 'agent', id: '8' },
      { ref: 'corteza::system:chatbot/9', kind: 'chatbot', id: '9' },
    ])
    expect(checkedEntries(null)).toEqual([])
  })
})

describe('enforcementMatches', () => {
  const e = enforcementFromApi(raw)

  it('searches titles and what the check looks for', () => {
    expect(enforcementMatches(e, {}, 'SUE')).toBe(true)
    expect(enforcementMatches(e, {}, 'passport')).toBe(false)
    expect(enforcementMatches({ ...e, kind: 'regex' }, {}, 'INV')).toBe(true)
    expect(enforcementMatches({ ...e, kind: 'regex' }, {}, 'SUE')).toBe(false)
  })

  it('filters by AI system and state', () => {
    expect(enforcementMatches(e, { aiSystemID: '5', status: 'active' })).toBe(true)
    expect(enforcementMatches(e, { aiSystemID: '6' })).toBe(false)
    expect(enforcementMatches(e, { status: 'paused' })).toBe(false)
  })
})
