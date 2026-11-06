import { describe, expect, it } from 'vitest'
import {
  agentCount,
  BASES,
  blankDpia,
  dpiaFromApi,
  dpiaMatches,
  dpiaPayload,
  dpiaSnapshot,
  hasAgent,
  RESULT_TONE,
} from './dpia'

const MODULE = 'corteza::compose:module/101'
const AGENT = 'corteza::system:agent/202'

const row = {
  projectDpiaID: '31',
  projectID: '7',
  name: 'Student interest matching',
  basis: 'e',
  result: 'required',
  meta: {
    purpose: 'Matches each student to courses.',
    subjects: 'Students, including under-18s',
    resources: [MODULE, AGENT],
    classification: { pdCats: ['identity'], mand: ['none'], list: 'no', crit: ['3', '8'] },
  },
  createdAt: '2026-10-01T10:00:00Z',
  updatedAt: '2026-10-02T10:00:00Z',
}

describe('dpiaFromApi', () => {
  it('flattens a row and fills the classification out to its stored shape', () => {
    expect(dpiaFromApi(row)).toEqual({
      id: '31',
      name: 'Student interest matching',
      purpose: 'Matches each student to courses.',
      subjects: 'Students, including under-18s',
      basis: 'e',
      result: 'required',
      resources: [MODULE, AGENT],
      classification: {
        pdCats: ['identity'],
        mand: ['none'],
        list: 'no',
        crit: ['3', '8'],
        exempt: '',
      },
      icon: '',
      color: '',
      createdAt: '2026-10-01T10:00:00Z',
      updatedAt: '2026-10-02T10:00:00Z',
    })
  })

  it('reads a bare row', () => {
    expect(dpiaFromApi({ projectDpiaID: 5 })).toEqual({ ...blankDpia(), id: '5' })
  })
})

describe('dpiaPayload', () => {
  it('sends the fields, the resources and the answers, never the result', () => {
    const d = { ...dpiaFromApi(row), name: '  Matching  ' }
    d.classification = { ...d.classification, list: undefined }
    expect(dpiaPayload(d)).toEqual({
      name: 'Matching',
      purpose: 'Matches each student to courses.',
      subjects: 'Students, including under-18s',
      basis: 'e',
      resources: [MODULE, AGENT],
      classification: {
        pdCats: ['identity'],
        mand: ['none'],
        list: '',
        crit: ['3', '8'],
        exempt: '',
      },
      icon: '',
      color: '',
    })
  })

  it('compares the same after a single choice is picked and cleared, and in any order', () => {
    const d = dpiaFromApi(row)
    const again = {
      ...d,
      resources: [AGENT, MODULE],
      classification: { ...d.classification, exempt: undefined },
    }
    expect(dpiaSnapshot(again)).toBe(dpiaSnapshot(d))
    expect(dpiaSnapshot({ ...d, basis: 'f' })).not.toBe(dpiaSnapshot(d))
  })
})

describe('agents', () => {
  it('counts the agents among the resources', () => {
    expect(agentCount([MODULE, AGENT, 'corteza::system:agent/203'])).toBe(2)
    expect(hasAgent([MODULE])).toBe(false)
    expect(hasAgent([MODULE, AGENT])).toBe(true)
  })
})

describe('dpiaMatches', () => {
  const d = dpiaFromApi(row)

  it('matches the name, purpose and data subjects', () => {
    expect(dpiaMatches(d, '')).toBe(true)
    expect(dpiaMatches(d, 'interest')).toBe(true)
    expect(dpiaMatches(d, 'COURSES')).toBe(true)
    expect(dpiaMatches(d, 'under-18')).toBe(true)
    expect(dpiaMatches(d, 'footage')).toBe(false)
  })
})

describe('constants', () => {
  it('lists the Art. 6(1) bases and a tone for every result', () => {
    expect(BASES).toEqual(['a', 'b', 'c', 'd', 'e', 'f'])
    for (const r of ['', 'out-of-scope', 'exempt', 'required', 'recommended', 'not-required'])
      expect(RESULT_TONE[r]).toBeTruthy()
  })
})
