import { describe, expect, it } from 'vitest'
import {
  hasRecorded,
  OVERSIGHT_POINTS,
  recorded,
  recordedLabel,
  TRANSPARENCY_POINTS,
} from './aiDocumentation'

describe('AI system documentation points', () => {
  it('lists the Art. 14 and Art. 13/50 points in the design order', () => {
    expect(OVERSIGHT_POINTS.map(p => p.key)).toEqual([
      'measures',
      'who',
      'competence',
      'capacity',
      'interpret',
      'stop',
      'override',
      'bias',
      'twoperson',
    ])
    expect(OVERSIGHT_POINTS.filter(p => !p.long).map(p => p.key)).toEqual(['who', 'twoperson'])
    expect(TRANSPARENCY_POINTS.map(p => p.key)).toEqual([
      'provider',
      'characteristics',
      'risks',
      'metrics',
      'inputdata',
      'oversightinfo',
      'lifetime',
      'logs',
      'disclosure',
      'marking',
      'emotion',
    ])
    expect(TRANSPARENCY_POINTS.filter(p => !p.long).map(p => p.key)).toEqual([
      'provider',
      'lifetime',
    ])
  })

  it('counts a point once it holds more than whitespace', () => {
    expect(recorded({}, OVERSIGHT_POINTS)).toEqual({ done: 0, total: 9 })
    expect(recorded({ who: 'The duty officer', stop: '  ' }, OVERSIGHT_POINTS)).toEqual({
      done: 1,
      total: 9,
    })
    expect(recordedLabel({ provider: 'Acme', logs: 'Daily export' }, TRANSPARENCY_POINTS)).toBe(
      '2/11',
    )
    expect(recordedLabel(undefined, TRANSPARENCY_POINTS)).toBe('0/11')
  })

  it('knows whether anything is recorded at all', () => {
    expect(hasRecorded({})).toBe(false)
    expect(hasRecorded({ who: ' ' })).toBe(false)
    expect(hasRecorded({ who: 'x' })).toBe(true)
    expect(hasRecorded(undefined)).toBe(false)
  })
})
