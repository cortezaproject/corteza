import { describe, expect, it } from 'vitest'
import { eventRow, statusTone } from './eventRow'

const log = raw => ({ id: raw.actionID, kind: 'log', at: raw.timestamp, raw })

describe('event rows', () => {
  it('reads an action-log entry as the Event log does', () => {
    const row = eventRow(
      log({
        actionID: '1',
        timestamp: '2026-11-21T17:44:00Z',
        resource: 'corteza::compose:module/5/7',
        action: 'reloadDALModels',
        description: 'reloaded DAL models',
        error: '',
        actorID: '42',
      }),
    )
    expect(row).toMatchObject({
      icon: 'pi pi-database',
      hue: 'indigo',
      failed: false,
      event: 'Module reload DAL models',
      detail: 'reloaded DAL models',
      actorID: '42',
      at: '2026-11-21T17:44:00Z',
    })
  })

  it('shows a sign-in with its kind and the person who signed in', () => {
    const row = eventRow(
      log({
        actionID: '2',
        timestamp: '2026-11-20T23:59:00Z',
        resource: 'system:auth',
        action: 'authenticate',
        description: 'successfully authenticated with password',
        actorID: '523432369651253249',
      }),
    )
    expect(row).toMatchObject({
      icon: 'pi pi-sign-in',
      hue: 'fuchsia',
      event: 'Auth authenticate',
      subject: '',
      detail: 'successfully authenticated with password',
      actorID: '523432369651253249',
    })
  })

  it('marks a failed entry and puts its error first', () => {
    const row = eventRow(
      log({
        actionID: '3',
        resource: 'corteza::system:agent/9',
        action: 'lookup',
        description: 'looked up agent',
        error: 'agent not found',
        actorID: '0',
      }),
    )
    expect(row.failed).toBe(true)
    expect(row.detail).toBe('agent not found')
    expect(row.actorID).toBe('')
  })

  it('names the subject a deleted resource leaves in its description', () => {
    const row = eventRow(
      log({
        actionID: '4',
        resource: 'corteza::system:user-group/77',
        action: 'delete',
        description: 'deleted Support agents',
      }),
    )
    expect(row.subject).toBe('Support agents')
  })

  it('reads a workflow session as a workflow run, failed or not', () => {
    const session = status => ({
      id: 's1',
      kind: 'session',
      at: '2026-11-24T08:12:00Z',
      title: 'Escalate overdue',
      detail: status === 'failed' ? 'step 3 timed out' : 'Completed',
      raw: { sessionID: 's1', status, createdBy: '7' },
    })
    expect(eventRow(session('failed'))).toMatchObject({
      icon: 'pi pi-sitemap',
      hue: 'orange',
      failed: true,
      event: 'Workflow run',
      subject: 'Escalate overdue',
      detail: 'step 3 timed out',
      actorID: '7',
    })
    expect(eventRow(session('completed')).failed).toBe(false)
  })

  it('falls back to a neutral tile for a kind it does not know', () => {
    const row = eventRow(log({ actionID: '5', resource: 'nowhere:thing', action: 'poke' }))
    expect(row).toMatchObject({ icon: 'pi pi-circle', hue: 'gray' })
  })
})

describe('status tones', () => {
  it('gives each status the tone of its meaning', () => {
    expect(statusTone('active')).toBe('positive')
    expect(statusTone('enabled')).toBe('positive')
    expect(statusTone('draft')).toBe('info')
    expect(statusTone('disabled')).toBe('attention')
    expect(statusTone('deleted')).toBe('neutral')
    expect(statusTone('archived')).toBe('neutral')
  })
})
