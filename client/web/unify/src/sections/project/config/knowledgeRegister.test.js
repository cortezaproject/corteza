import { describe, expect, it } from 'vitest'
import {
  blankEntry,
  knowledgeBasesAnswer,
  knowledgeRegisterFromApi,
  knowledgeRegisterMatches,
  knowledgeRegisterPayload,
} from './knowledgeRegister'

const row = {
  projectKnowledgeRegisterID: '51',
  name: 'Claims handbook',
  status: 'approved',
  intendedUse: 'decision-support',
  knowledgeBaseID: '70',
  ownerID: '7',
  meta: {
    moduleIDs: ['20', '21'],
    docTypes: 'policies, FAQs',
    thirdParty: 'yes',
    thirdPartyCategory: 'limited',
    languages: ['English'],
    reviews: [
      { id: 'r1', title: 'Accuracy', type: 'content-accuracy', status: 'open', backlog: ['x'] },
    ],
  },
  updatedAt: '2026-10-15T10:00:00Z',
}

describe('knowledge register entries', () => {
  it('round-trips a row through the entry and back to a payload', () => {
    const e = knowledgeRegisterFromApi(row)
    expect(e).toMatchObject({
      id: '51',
      name: 'Claims handbook',
      status: 'approved',
      knowledgeBaseID: '70',
      ownerID: '7',
      moduleIDs: ['20', '21'],
      thirdParty: 'yes',
      reviews: [{ id: 'r1', title: 'Accuracy', backlog: ['x'] }],
    })
    expect(knowledgeRegisterPayload(e)).toMatchObject({
      name: 'Claims handbook',
      knowledgeBaseID: '70',
      moduleIDs: ['20', '21'],
      thirdPartyCategory: 'limited',
      reviews: [{ id: 'r1', reviewerID: '', due: null }],
      updatedAt: '2026-10-15T10:00:00Z',
    })
  })

  it('sends an unbound entry with zero ids and drops the category without a third party', () => {
    const e = { ...blankEntry(), name: ' Help ', thirdParty: 'no', thirdPartyCategory: 'high' }
    expect(knowledgeRegisterPayload(e)).toMatchObject({
      name: 'Help',
      knowledgeBaseID: '0',
      ownerID: '0',
      thirdPartyCategory: '',
    })
  })

  it('filters by status and use and searches the free text', () => {
    const e = knowledgeRegisterFromApi(row)
    expect(knowledgeRegisterMatches(e, { status: 'approved' })).toBe(true)
    expect(knowledgeRegisterMatches(e, { status: 'draft' })).toBe(false)
    expect(knowledgeRegisterMatches(e, { intendedUse: 'informational' })).toBe(false)
    expect(knowledgeRegisterMatches(e, {}, 'faq')).toBe(true)
    expect(knowledgeRegisterMatches(e, {}, 'nothing')).toBe(false)
  })

  it('reads the project-level answer', () => {
    expect(knowledgeBasesAnswer({ config: { dataGovernance: { knowledgeBases: 'yes' } } })).toBe(
      'yes',
    )
    expect(knowledgeBasesAnswer({ config: {} })).toBe('')
    expect(knowledgeBasesAnswer(null)).toBe('')
  })
})
