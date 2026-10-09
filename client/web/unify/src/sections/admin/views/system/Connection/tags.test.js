import { describe, expect, it } from 'vitest'
import { connectorTagLabel } from './tags'

const known = { 'system.connections.tags.api': 'API' }
const t = key => known[key]
const te = key => key in known

describe('connectorTagLabel', () => {
  it('names a known tag by its translation', () => {
    expect(connectorTagLabel(t, te, 'api')).toBe('API')
  })

  it('puts an unknown tag in words', () => {
    expect(connectorTagLabel(t, te, 'task-management')).toBe('Task management')
    expect(connectorTagLabel(t, te, 'big_data')).toBe('Big data')
  })
})
