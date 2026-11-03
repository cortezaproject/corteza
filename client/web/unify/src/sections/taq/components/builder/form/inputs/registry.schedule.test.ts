import { describe, it, expect } from 'vitest'
import { components } from '@planetcrust/human-vue'
import { resolveInputComponent } from './registry'

// The interval trigger's schedule, and any construct input typed Cron, is
// built with the schedule builder rather than typed as cron.
describe('TAQ registries — schedules', () => {
  it.each(['Cron', 'Interval'])('edits a %s input with the schedule builder', type => {
    expect(resolveInputComponent(type)).toBe(components.CInputSchedule)
  })
})
