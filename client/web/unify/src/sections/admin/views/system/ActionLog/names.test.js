import { describe, expect, it, vi } from 'vitest'
import { namedByParent, resourceTarget, useNames } from './names'

describe('resourceTarget', () => {
  it('names a record by its module', () => {
    expect(resourceTarget('corteza::compose:record/1/2/3')).toBe('compose:module/1/2')
  })

  it('names a system resource by its own ID', () => {
    expect(resourceTarget('corteza::system:role/5')).toBe('system:role/5')
  })

  it('names nothing for a wildcard, a bare type or a type with no reader', () => {
    expect(resourceTarget('corteza::compose:namespace/*')).toBe('')
    expect(resourceTarget('corteza::system:user')).toBe('')
    expect(resourceTarget('corteza::system:auth')).toBe('')
    expect(resourceTarget('')).toBe('')
  })
})

describe('useNames', () => {
  it('reads what a resource names once, and shows nothing for one it cannot read', async () => {
    const moduleRead = vi.fn(async () => ({ name: 'Ticket' }))
    const roleRead = vi.fn(async () => {
      throw new Error('gone')
    })
    const names = useNames({ system: { roleRead }, compose: { moduleRead }, automation: {} })

    await names.resolve([
      { resource: 'corteza::compose:record/1/2/3' },
      { resource: 'corteza::compose:record/1/2/4' },
      { resource: 'corteza::system:role/9' },
    ])

    expect(moduleRead).toHaveBeenCalledOnce()
    expect(moduleRead).toHaveBeenCalledWith({ namespaceID: '1', moduleID: '2' })
    expect(names.resourceName('corteza::compose:record/1/2/4')).toBe('Ticket')
    expect(names.resourceName('corteza::system:role/9')).toBe('')
  })
})

describe('namedByParent', () => {
  it('holds for a record and a field, not for a resource named itself', () => {
    expect(namedByParent('corteza::compose:record/1/2/3')).toBe(true)
    expect(namedByParent('corteza::compose:module-field/1/2/3')).toBe(true)
    expect(namedByParent('corteza::system:role/5')).toBe(false)
  })

  it('keeps the tag of a read project: name, version, icon and colour', async () => {
    const projectRead = vi.fn(async () => ({
      name: 'Talent Screening',
      revision: 1,
      meta: { icon: 'pi pi-briefcase', color: 'violet' },
    }))
    const names = useNames({ system: { projectRead }, compose: {}, automation: {} })

    await names.resolve([{ projectID: '7' }])

    expect(names.project('7')).toEqual({
      name: 'Talent Screening',
      version: 'v2',
      icon: 'pi pi-briefcase',
      hue: 'violet',
    })
    expect(names.name('project', '7')).toBe('Talent Screening')
    expect(names.project('8')).toBeNull()
  })
})
