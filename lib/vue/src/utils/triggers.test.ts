import { describe, expect, it } from 'vitest'
import { triggerEventLabel, triggerLabel, triggerShortLabel } from './triggers'

describe('triggerLabel', () => {
  it('names the resource and the event', () => {
    expect(triggerLabel({ resourceType: 'compose:record', eventType: 'afterUpdate' })).toBe(
      'Compose - Record · After Update',
    )
    expect(triggerLabel({ resourceType: 'system', eventType: 'onManual' })).toBe('System · Manual')
  })

  it('is the resource alone without an event, and empty without a resource', () => {
    expect(triggerLabel({ resourceType: 'system:auth-client' })).toBe('System - Auth Client')
    expect(triggerLabel({})).toBe('')
    expect(triggerEventLabel('')).toBe('')
  })
})

describe('triggerShortLabel', () => {
  it('keeps only the last part of the resource', () => {
    expect(triggerShortLabel({ resourceType: 'compose:record', eventType: 'afterUpdate' })).toBe(
      'Record · After Update',
    )
    expect(triggerShortLabel({ resourceType: 'system', eventType: 'onManual' })).toBe(
      'System · Manual',
    )
    expect(triggerShortLabel({})).toBe('')
  })
})

describe('a repeated event', () => {
  it('is said once', () => {
    const agentic = { resourceType: 'automation:trigger:agentic', eventType: 'onAgentic' }
    expect(triggerShortLabel(agentic)).toBe('Agentic')
    expect(triggerLabel(agentic)).toBe('Automation - Trigger - Agentic')
  })
})
