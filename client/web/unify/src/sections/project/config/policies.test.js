import { describe, expect, it } from 'vitest'
import {
  blankPolicy,
  bumpVersion,
  clausesOf,
  nextPolicy,
  policyChanges,
  policyFromApi,
  policyPayload,
} from './policies'

const raw = {
  projectPolicyID: '9',
  title: 'Oversight',
  category: 'oversight',
  status: 'active',
  kind: 'text',
  version: '0.2',
  body: '1. Scope\ntext\n2) Review',
  ownerID: '0',
  updatedAt: '2026-09-01T10:00:00Z',
  meta: {
    appVersion: 'v1',
    clauses: ['Scope', 'Review'],
    history: [{ version: '0.2', appVersion: 'v1', at: '2026-09-01T10:00:00Z', by: '5', note: 'x' }],
  },
}

describe('policies', () => {
  it('reads the numbered clause headings off the body', () => {
    expect(clausesOf(raw.body)).toEqual(['Scope', 'Review'])
    expect(clausesOf('no numbers\n  3. Third ')).toEqual(['Third'])
  })

  it('bumps the minor version, starting a new policy at 0.1', () => {
    expect(bumpVersion('')).toBe('0.1')
    expect(bumpVersion('0.9')).toBe('0.10')
    expect(bumpVersion('2.3')).toBe('2.4')
  })

  it('names what a save changes, and a first save as created', () => {
    const prev = policyFromApi(raw)
    expect(policyChanges(null, blankPolicy())).toEqual(['created'])
    expect(policyChanges(prev, { ...prev, status: 'archived', body: 'new' })).toEqual([
      'status',
      'body',
    ])
  })

  // The row → record → body round trip keeps everything, and a save adds one
  // history entry on top with the next version.
  it('round-trips a row through the record into the request body', () => {
    const prev = policyFromApi(raw)
    expect(prev.ownerID).toBe('')
    const next = nextPolicy(prev, { ...prev, body: '1. Only' }, { by: '7', at: 'T', note: 'n' })
    const body = policyPayload(next)

    expect(body).toMatchObject({
      title: 'Oversight',
      category: 'oversight',
      version: '0.3',
      appVersion: 'v1',
      ownerID: '0',
      clauses: ['Only'],
      updatedAt: '2026-09-01T10:00:00Z',
    })
    expect(body.history.map(h => [h.version, h.by, h.note])).toEqual([
      ['0.3', '7', 'n'],
      ['0.2', '5', 'x'],
    ])
    expect(policyFromApi({ ...raw, meta: { ...raw.meta, history: body.history } }).history).toEqual(
      next.history,
    )
  })

  it('leaves updatedAt out of a new policy', () => {
    const body = policyPayload(nextPolicy(null, blankPolicy('v2'), { by: '1', at: 'T', note: 'n' }))
    expect(body).not.toHaveProperty('updatedAt')
    expect(body.history).toHaveLength(1)
    expect(body.version).toBe('0.1')
  })
})
