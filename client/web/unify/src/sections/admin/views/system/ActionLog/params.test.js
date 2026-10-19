import { describe, expect, it } from 'vitest'
import { buildParams } from './params'

const empty = {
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

describe('buildParams', () => {
  it('sends only the filters that are set', () => {
    expect(buildParams(empty)).toEqual({ limit: 50 })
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
})
