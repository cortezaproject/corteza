import { describe, expect, it } from 'vitest'
import { buildParams, rangeBounds } from './params'

const empty = {
  range: 'any',
  from: null,
  to: null,
  resource: '',
  action: '',
  origin: '',
  actorID: '',
  agentID: '',
  authClientID: '',
  projectID: '',
  severity: null,
}

const NOW = new Date('2026-10-19T12:00:00Z')

describe('buildParams', () => {
  it('sends only the filters that are set', () => {
    expect(buildParams(empty, undefined, NOW)).toEqual({ limit: 50 })
  })

  it('sends a resource type as picked, for the server to match everything under it', () => {
    expect(buildParams({ ...empty, resource: 'corteza::compose:record' }).resource).toBe(
      'corteza::compose:record',
    )
  })

  it('sends the agent, client, project and severity picked', () => {
    expect(
      buildParams({ ...empty, agentID: '7', authClientID: '8', projectID: '9', severity: 0 }),
    ).toMatchObject({ agentID: '7', authClientID: '8', projectID: '9', severity: '0' })
  })

  it('pages from the last event loaded', () => {
    expect(buildParams(empty, '42').beforeActionID).toBe('42')
  })

  it('starts a preset range that long before now, open-ended', () => {
    expect(buildParams({ ...empty, range: '24h' }, undefined, NOW)).toMatchObject({
      from: '2026-10-18T12:00:00.000Z',
      to: undefined,
    })
  })

  it('sends the dates picked for a custom range, and only for it', () => {
    const from = new Date('2026-10-01T00:00:00Z')
    const to = new Date('2026-10-02T00:00:00Z')
    expect(rangeBounds({ range: 'custom', from, to })).toEqual({ from, to })
    expect(rangeBounds({ range: 'any', from, to })).toEqual({ from: null, to: null })
  })
})
