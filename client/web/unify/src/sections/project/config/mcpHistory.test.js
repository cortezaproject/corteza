import { describe, expect, it } from 'vitest'
import {
  CALL_KINDS,
  STATUS_TONES,
  areaOf,
  callKind,
  clientLabel,
  durationLabel,
  durationMinutes,
  statsLine,
  toolChain,
  historyQuery,
} from './mcpHistory'

const t = (key, args = {}, n) =>
  `${key.split('.').pop()}${n !== undefined ? `:${n}` : ''}${Object.keys(args).length ? JSON.stringify(args) : ''}`

describe('mcpHistory', () => {
  it('gives every status a tone and every call kind a style', () => {
    expect(Object.keys(STATUS_TONES)).toEqual(['applied', 'readOnly', 'denied', 'failed'])
    expect(Object.keys(CALL_KINDS)).toEqual(['read', 'write', 'denied', 'failed'])
    expect(callKind('unknown')).toBe(CALL_KINDS.read)
  })

  it('joins the tools in call order', () => {
    expect(toolChain(['a', 'b', 'c'])).toBe('a → b → c')
    expect(toolChain(undefined)).toBe('')
  })

  it('counts whole minutes and reads them', () => {
    const at = '2026-11-09T09:12:00Z'
    expect(durationMinutes(at, '2026-11-09T09:26:30Z')).toBe(14)
    expect(durationMinutes(at, at)).toBe(0)
    expect(durationLabel(t, at, '2026-11-09T09:12:40Z')).toBe('underMinute')
    expect(durationLabel(t, at, '2026-11-09T09:26:00Z')).toBe('minutes{"min":14}')
    expect(durationLabel(t, at, '2026-11-09T10:17:00Z')).toBe('hoursMinutes{"h":1,"min":5}')
    expect(durationLabel(t, at, '2026-11-09T11:12:00Z')).toBe('hours{"h":2}')
  })

  it('reads a session as calls, writes, duration and changes', () => {
    const s = {
      callCount: 6,
      writeCount: 4,
      changeCount: 0,
      startedAt: '2026-11-09T09:12:00Z',
      endedAt: '2026-11-09T09:26:00Z',
    }
    expect(statsLine(t, s)).toBe(
      'calls:6{"count":6} · writes:4{"count":4} · minutes{"min":14} · noChanges',
    )
    expect(statsLine(t, { ...s, changeCount: 3 })).toContain('changes:3')
  })

  it('names the client with its version when it gave one', () => {
    expect(clientLabel({ clientName: 'claude-code', clientVersion: '2.3.0' })).toBe(
      'claude-code · 2.3.0',
    )
    expect(clientLabel({ clientName: 'claude-ai', clientVersion: '' })).toBe('claude-ai')
  })

  it('splits a section key from a stage alone', () => {
    expect(areaOf('setup.cdn')).toEqual({ stage: 'setup', section: 'cdn' })
    expect(areaOf('manage')).toEqual({ stage: 'manage', section: '' })
  })

  it('asks the server for the filter it is given, and nothing unset', () => {
    const now = new Date('2026-11-09T12:00:00Z')
    expect(historyQuery({ status: '', client: '', person: '', range: '' }, now)).toEqual({})
    expect(
      historyQuery({ status: 'denied', client: 'Claude Code', person: '42', range: '5D' }, now),
    ).toEqual({
      status: ['denied'],
      client: ['Claude Code'],
      userID: ['42'],
      from: '2026-11-05T00:00:00.000Z',
    })
    expect(historyQuery({ project: '0' }, now)).toEqual({ projectID: ['0'] })
  })
})
