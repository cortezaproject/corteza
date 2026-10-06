import { describe, expect, it } from 'vitest'
import { lastChangeOf } from './projects'

describe('when a project last changed', () => {
  it('takes the latest of the project row and its last recorded action', () => {
    const p = { createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-02-01T00:00:00Z' }
    expect(lastChangeOf(p, '2026-03-01T00:00:00Z')).toBe('2026-03-01T00:00:00Z')
    expect(lastChangeOf(p, '2026-01-15T00:00:00Z')).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf(p)).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf({ createdAt: '2026-01-01T00:00:00Z' })).toBe('2026-01-01T00:00:00Z')
  })
})
