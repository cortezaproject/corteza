import { describe, expect, it } from 'vitest'
import {
  addEntry,
  backupStanding,
  canAddEntry,
  normalizeInfrastructure,
  productionCount,
  removeEntry,
  setProduction,
  suggestionsFor,
  toggleBackupAt,
} from './infrastructure'

describe('infrastructure', () => {
  const infra = normalizeInfrastructure({
    entries: [
      { id: 'a', name: 'Hetzner — Helsinki', production: true },
      { id: 'b', name: 'OVHcloud — Roubaix' },
    ],
    backup: true,
    backupAt: ['b'],
  })

  it('reads a missing declaration as empty', () => {
    expect(normalizeInfrastructure(null)).toEqual({ entries: [], backup: false, backupAt: [] })
  })

  it('adds a new name once, running production', () => {
    expect(canAddEntry(infra, '  ')).toBe(false)
    expect(canAddEntry(infra, 'hetzner — helsinki ')).toBe(false)
    expect(canAddEntry(infra, 'AWS')).toBe(true)
    expect(addEntry(infra, ' AWS ').entries.at(-1)).toEqual({
      id: '',
      name: 'AWS',
      production: true,
    })
  })

  it('removes an entry with its backup location', () => {
    const next = removeEntry(infra, 'b')
    expect(next.entries.map(e => e.id)).toEqual(['a'])
    expect(next.backupAt).toEqual([])
  })

  it('counts production and says where the backups stand', () => {
    expect(productionCount(infra)).toBe(1)
    expect(backupStanding(infra)).toEqual({ key: 'offProduction', names: 'OVHcloud — Roubaix' })

    const onProd = toggleBackupAt(toggleBackupAt(infra, 'b', false), 'a', true)
    expect(backupStanding(onProd).key).toBe('allProduction')
    expect(backupStanding(setProduction(onProd, 'a', false)).key).toBe('offProduction')
    expect(backupStanding(toggleBackupAt(infra, 'b', false)).key).toBe('none')
  })

  it('suggests names not entered yet', () => {
    expect(suggestionsFor(addEntry(infra, 'Hetzner'), 'hetz')).toEqual([])
    expect(suggestionsFor(infra, 'goo')).toEqual(['Google Cloud'])
    expect(suggestionsFor(infra, '')).toContain('AWS')
  })
})
