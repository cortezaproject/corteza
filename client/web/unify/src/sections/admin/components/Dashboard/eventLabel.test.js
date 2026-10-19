import { describe, expect, it } from 'vitest'
import { describeEvent, humanizeAction } from './eventLabel'

describe('event labels', () => {
  it('reads the resource type and action from the action-log vocabulary', () => {
    expect(describeEvent('corteza::compose:namespace/*', 'lookup')).toBe('Namespace lookup')
    expect(describeEvent('system:user-group', 'members')).toMatch(/^User group /)
  })

  it('spells unknown actions out, keeping acronyms', () => {
    expect(humanizeAction('reloadDALModels')).toBe('reload DAL Models')
    expect(describeEvent('corteza::compose:module', 'reloadDALModels')).toBe(
      'Module reload DAL models',
    )
    expect(describeEvent('system:user', 'getExecutionTrace')).toBe('User get execution trace')
  })

  it('calls an NG automation a TAQ, and says how it was run', () => {
    const taq = 'corteza::automation:ng-automation/1'
    expect(describeEvent(taq, 'execAndWait')).toBe('TAQ run and wait')
    expect(describeEvent(taq, 'exec')).toBe('TAQ run in background')
    expect(describeEvent(taq, 'run')).toBe('TAQ run')
  })

  it('reads an unknown resource type from its last segment', () => {
    expect(describeEvent('system:auth', 'authenticate')).toBe('Auth authenticate')
  })

  it('never shows a raw resource path', () => {
    expect(describeEvent('corteza::compose:record/1/2/3', 'update')).not.toContain('/')
  })
})
