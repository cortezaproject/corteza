import { describe, expect, it } from 'vitest'
import { lastChangeOf, projectName } from './projects'

const t = k => k

describe("a project's name", () => {
  it('is the name it was given, trimmed', () => {
    expect(projectName({ handle: 'support_desk', meta: { short: ' Support Desk ' } }, t)).toBe(
      'Support Desk',
    )
  })

  it('is Untitled, never the address name, when it has none', () => {
    expect(projectName({ handle: 'project_2', meta: { short: '' } }, t)).toBe(
      'project.list.untitled',
    )
    expect(projectName({ handle: 'project', meta: {} }, t)).toBe('project.list.untitled')
    expect(projectName(null, t)).toBe('project.list.untitled')
  })
})

describe('when a project last changed', () => {
  it('takes the latest of the project row and its last recorded action', () => {
    const p = { createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-02-01T00:00:00Z' }
    expect(lastChangeOf(p, '2026-03-01T00:00:00Z')).toBe('2026-03-01T00:00:00Z')
    expect(lastChangeOf(p, '2026-01-15T00:00:00Z')).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf(p)).toBe('2026-02-01T00:00:00Z')
    expect(lastChangeOf({ createdAt: '2026-01-01T00:00:00Z' })).toBe('2026-01-01T00:00:00Z')
  })
})
