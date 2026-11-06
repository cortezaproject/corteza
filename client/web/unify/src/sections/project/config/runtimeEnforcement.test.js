import { describe, expect, it } from 'vitest'
import {
  blankEnforcement,
  checkedEntries,
  duplicateOf,
  enforcementFromApi,
  enforcementMatches,
  enforcementPayload,
  enforcementSnapshot,
  parseTerms,
} from './runtimeEnforcement'

const raw = {
  projectRuntimeEnforcementID: '71',
  title: 'Restricted advice',
  status: 'active',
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
      action: 'rephrase',
      matching: 'exact',
      aiSystemID: '5',
      riskScenarioID: '0',
      resourceRef: 'corteza::system:chatbot/9',
      ownerID: '3',
      terms: ['legal advice', 'you should sue'],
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

  it('starts as a draft that blocks and matches stems', () => {
    expect(blankEnforcement()).toMatchObject({ status: 'draft', action: 'block', matching: 'stem' })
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

  it('searches titles and terms', () => {
    expect(enforcementMatches(e, {}, 'SUE')).toBe(true)
    expect(enforcementMatches(e, {}, 'passport')).toBe(false)
  })

  it('filters by AI system and state', () => {
    expect(enforcementMatches(e, { aiSystemID: '5', status: 'active' })).toBe(true)
    expect(enforcementMatches(e, { aiSystemID: '6' })).toBe(false)
    expect(enforcementMatches(e, { status: 'paused' })).toBe(false)
  })
})
