import { describe, expect, it } from 'vitest'
import {
  automationLabel,
  automationRoute,
  runDuration,
  runKindIcon,
  runKindTint,
  runKindType,
  runRoute,
  runStatusSeverity,
} from './runs'

describe('runs log', () => {
  it('opens each kind of run in its own detail page and editor', () => {
    const taq = { kind: 'taq', runID: '1', automationID: '9' }
    const wf = { kind: 'workflow', runID: '2', automationID: '8' }
    expect(runRoute(taq)).toEqual({ name: 'automation.sessions.taq', params: { runID: '1' } })
    expect(runRoute(wf)).toEqual({ name: 'automation.sessions.view', params: { sessionID: '2' } })
    expect(automationRoute(taq).params).toEqual({ automationID: '9' })
    expect(automationRoute(wf).params).toEqual({ workflowID: '8' })
  })

  it('names a run by its automation, falling back to the handle and then the ID', () => {
    expect(
      automationLabel({ automationName: 'Sync', automationHandle: 'sync', automationID: '1' }),
    ).toBe('Sync')
    expect(
      automationLabel({ automationName: '', automationHandle: 'sync', automationID: '1' }),
    ).toBe('sync')
    expect(automationLabel({ automationName: '', automationHandle: '', automationID: '1' })).toBe(
      '1',
    )
  })

  it('reads a duration at the scale it has', () => {
    const at = s => ({
      startedAt: '2026-10-19T10:00:00Z',
      completedAt: new Date(Date.parse('2026-10-19T10:00:00Z') + s * 1000).toISOString(),
    })
    expect(runDuration(at(0.25))).toBe('250 ms')
    expect(runDuration(at(4.2))).toBe('4.2 s')
    expect(runDuration(at(192))).toBe('3 min 12 s')
    expect(runDuration(at(7200))).toBe('2 h')
    expect(runDuration({ startedAt: '2026-10-19T10:00:00Z' })).toBe('')
    expect(runDuration({ startedAt: '2026-10-19T10:00:00Z' }, '2026-10-19T10:01:00Z')).toBe('1 min')
  })

  it('tones each status, an unknown one neutrally', () => {
    expect(runStatusSeverity('failed')).toBe('danger')
    expect(runStatusSeverity('waiting')).toBe('warn')
    expect(runStatusSeverity('paused')).toBe('secondary')
  })

  it('gives each engine its own icon', () => {
    expect(runKindIcon('taq')).toBe('pi pi-bolt')
    expect(runKindIcon('workflow')).toBe('pi pi-sitemap')
    expect(runKindIcon('other')).toBe('')
  })

  it('names each engine by its RBAC type and tints it in the kind hue', () => {
    expect(runKindType('taq')).toBe('automation:ng-automation')
    expect(runKindType('workflow')).toBe('automation:workflow')
    expect(runKindType('other')).toBe('')
    expect(runKindTint('taq')).toContain('text-orange-600')
    expect(runKindTint('workflow')).toContain('text-teal-600')
    expect(runKindTint('other')).toBe('text-muted-color')
  })
})
