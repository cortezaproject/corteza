import { describe, expect, it } from 'vitest'
import {
  addEntry,
  backupStanding,
  canAddEntry,
  lacksFailover,
  normalizeInfrastructure,
  productionCount,
  removeEntry,
  setFailover,
  setProduction,
  setSelfHosted,
  toggleBackupAt,
  untakenSuggestions,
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
      selfHosted: false,
      failover: '',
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

  it('reads an entry saved without hosting or failover as managed with none declared', () => {
    expect(infra.entries[0]).toMatchObject({ selfHosted: false, failover: '' })
  })

  it('sets how an entry is hosted and its failover, trimmed', () => {
    const next = setFailover(setSelfHosted(infra, 'a', true), 'a', '  Falkenstein ')
    expect(next.entries[0]).toMatchObject({ selfHosted: true, failover: 'Falkenstein' })
    expect(next.entries[1]).toMatchObject({ selfHosted: false, failover: '' })
  })

  it('flags only an entry running production with no failover', () => {
    const [a, b] = infra.entries
    expect(lacksFailover(a)).toBe(true)
    expect(lacksFailover(b)).toBe(false)
    expect(lacksFailover(setFailover(infra, 'a', 'Falkenstein').entries[0])).toBe(false)
    expect(lacksFailover(setFailover(infra, 'a', '   ').entries[0])).toBe(true)
  })

  it('suggests names not entered yet', () => {
    expect(untakenSuggestions(addEntry(infra, 'hetzner'))).not.toContain('Hetzner')
    expect(untakenSuggestions(infra)).toContain('Hetzner')
  })
})
