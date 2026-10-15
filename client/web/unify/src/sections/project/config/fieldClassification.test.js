import { describe, expect, it } from 'vitest'
import {
  classificationRows,
  fieldClassificationFromApi,
  fieldClassificationPayload,
  groupRows,
  knowledgeBaseModules,
} from './fieldClassification'

const modules = [
  { id: '1', name: 'Customer', fields: [{ name: 'email' }, { name: 'name' }] },
  { id: '2', name: 'Ticket', fields: [{ name: 'subject' }] },
]
const classifications = [
  fieldClassificationFromApi({
    projectFieldClassificationID: '9',
    moduleID: '1',
    fieldName: 'email',
    level: 'confidential',
  }),
]

describe('field classifications', () => {
  it('round-trips a row', () => {
    expect(classifications[0]).toEqual({
      id: '9',
      moduleID: '1',
      fieldName: 'email',
      level: 'confidential',
      updatedAt: null,
    })
    expect(fieldClassificationPayload(classifications[0])).toEqual({
      moduleID: '1',
      fieldName: 'email',
      level: 'confidential',
      updatedAt: null,
    })
  })

  it('gives every field a row, unclassified without a classification', () => {
    const rows = classificationRows(modules, classifications)
    expect(rows.map(r => [r.module.id, r.field.name, r.level])).toEqual([
      ['1', 'email', 'confidential'],
      ['1', 'name', 'unclassified'],
      ['2', 'subject', 'unclassified'],
    ])
    expect(rows[0].classification.id).toBe('9')
    expect(rows[1].classification).toBeNull()
  })

  it('groups by level in level order, or by module', () => {
    const rows = classificationRows(modules, classifications)
    expect(groupRows(rows, 'sensitivity').map(g => [g.level, g.rows.length])).toEqual([
      ['unclassified', 2],
      ['confidential', 1],
    ])
    expect(groupRows(rows, 'module').map(g => [g.module.name, g.rows.length])).toEqual([
      ['Customer', 2],
      ['Ticket', 1],
    ])
  })

  it('collects the modules knowledge bases are built on', () => {
    expect(knowledgeBaseModules([{ moduleIDs: ['1'] }, { moduleIDs: ['1', '3'] }])).toEqual(
      new Set(['1', '3']),
    )
  })
})
