import { describe, expect, it } from 'vitest'
import {
  blankPolicy,
  bumpVersion,
  clausesOf,
  policyContent,
  policyFromApi,
  policyKindIcon,
  policyMatches,
  policyPayload,
  policySnapshot,
  policyVersion,
  policyVersionOptions,
  wordExcerpt,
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

  // An autosave writes the content as it stands: same version, same history,
  // the clause list re-read from the body.
  it('writes content without touching the version or the history', () => {
    const prev = policyFromApi(raw)
    const body = policyPayload(policyContent({ ...prev, title: 'Renamed', body: '1. Only' }))
    expect(body).toMatchObject({ title: 'Renamed', version: '0.2', clauses: ['Only'] })
    expect(body.history).toEqual(policyPayload(prev).history)
  })

  it('saves a version as one history entry on top with the next version', () => {
    const prev = policyFromApi(raw)
    const next = policyVersion(prev, { by: '7', at: 'T', note: 'Updated' })
    expect(next.version).toBe('0.3')
    expect(next.history.map(h => [h.version, h.note])).toEqual([
      ['0.3', 'Updated'],
      ['0.2', 'x'],
    ])
    expect(prev.history).toHaveLength(1)
  })

  // Only the edited fields count as a change, and a policy with no title
  // is not saved at all.
  it('compares the edited fields only, and nothing without a title', () => {
    const prev = policyFromApi(raw)
    expect(policySnapshot({ ...prev, updatedAt: 'later', history: [] })).toBe(policySnapshot(prev))
    expect(policySnapshot({ ...prev, status: 'archived' })).not.toBe(policySnapshot(prev))
    expect(policySnapshot({ ...prev, title: '  ' })).toBeNull()
    expect(policySnapshot(blankPolicy())).toBeNull()
  })

  // The row → record → body round trip keeps everything, and a save adds one
  // history entry on top with the next version.
  it('round-trips a row through the record into the request body', () => {
    const prev = policyFromApi(raw)
    expect(prev.ownerID).toBe('')
    const next = policyVersion({ ...prev, body: '1. Only' }, { by: '7', at: 'T', note: 'n' })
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

  // The version segment offers only versions some policy applies to, in
  // version order, with the state the chain holds for each.
  it('offers each version some policy applies to, once, in order', () => {
    const policies = ['v10', 'v2', '', 'v2', 'v1'].map(appVersion => ({ appVersion }))
    const versions = [
      { label: 'v2', state: 'draft' },
      { label: 'v1', state: 'active' },
    ]
    expect(policyVersionOptions(policies, versions)).toEqual([
      { label: 'v1', state: 'active' },
      { label: 'v2', state: 'draft' },
      { label: 'v10', state: '' },
    ])
    expect(policyVersionOptions([])).toEqual([])
  })

  it('creates a new policy at 0.1 with one entry and no updatedAt', () => {
    const body = policyPayload(policyVersion(blankPolicy('v2'), { by: '1', at: 'T', note: 'n' }))
    expect(body).not.toHaveProperty('updatedAt')
    expect(body.history).toHaveLength(1)
    expect(body.version).toBe('0.1')
  })
})

describe('policyMatches', () => {
  const p = { ...blankPolicy('v2'), title: 'Oversight', body: '1. Scope', kind: 'text' }

  it('passes everything with no filter or search', () => {
    expect(policyMatches(p)).toBe(true)
    expect(policyMatches(p, { version: '', kind: '' }, '  ')).toBe(true)
  })

  it('filters by project version and format', () => {
    expect(policyMatches(p, { version: 'v2' })).toBe(true)
    expect(policyMatches(p, { version: 'v1' })).toBe(false)
    expect(policyMatches(p, { kind: 'pdf' })).toBe(false)
    expect(policyMatches({ ...p, kind: 'pdf' }, { version: 'v2', kind: 'pdf' })).toBe(true)
  })

  it('searches the title, the body and the file name', () => {
    expect(policyMatches(p, {}, 'SCOPE')).toBe(true)
    expect(policyMatches({ ...p, fileName: 'signed.pdf' }, {}, 'signed')).toBe(true)
    expect(policyMatches(p, {}, 'retention')).toBe(false)
  })
})

describe('policyKindIcon', () => {
  it('gives each format its icon, and an unknown one the text icon', () => {
    expect(policyKindIcon('text')).toBe('pi pi-file')
    expect(policyKindIcon('pdf')).toBe('pi pi-file-pdf')
    expect(policyKindIcon('docx')).toBe('pi pi-file')
  })
})

describe('policy excerpt', () => {
  it('keeps whole words and marks a cut with an ellipsis', () => {
    expect(wordExcerpt('Short and sweet.', 180)).toBe('Short and sweet.')
    expect(wordExcerpt('  One\n two   three ', 180)).toBe('One two three')
    expect(wordExcerpt('Annual leave is approved by the line manager', 20)).toBe('Annual leave is…')
    expect(wordExcerpt('Supercalifragilistic word', 10)).toBe('Supercalif…')
    expect(wordExcerpt('', 10)).toBe('')
  })
})
