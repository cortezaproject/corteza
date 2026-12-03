import { describe, expect, it } from 'vitest'
import { moreMenuItems } from './moreMenu'

const all = () => true
const keys = groups => groups.map(g => g.map(i => i.key))

describe('moreMenuItems', () => {
  it('lists the export, permissions, then the logs', () => {
    expect(
      keys(moreMenuItems({ version: 'v1', canExport: true, canGrant: true, reads: all })),
    ).toEqual([['export'], ['permissions'], ['changelog', 'eventLog']])
  })

  it('names the version it exports and where each page opens', () => {
    const [[exp], , [changelog, eventLog]] = moreMenuItems({
      version: 'v2',
      canExport: true,
      canGrant: true,
      reads: all,
    })
    expect(exp.version).toBe('v2')
    expect(changelog).toMatchObject({ stage: 'changelog', section: undefined })
    expect(eventLog).toMatchObject({ stage: 'manage', section: 'eventLog' })
  })

  it('offers permissions only to whoever may grant them', () => {
    expect(
      keys(moreMenuItems({ version: 'v1', canExport: true, canGrant: false, reads: all })),
    ).toEqual([['export'], ['changelog', 'eventLog']])
  })

  it('leaves out a page the roles do not let the viewer read', () => {
    const reads = area => area !== 'manage.eventLog'
    expect(keys(moreMenuItems({ version: 'v1', canExport: true, canGrant: false, reads }))).toEqual(
      [['export'], ['changelog']],
    )
  })

  it('offers the export only to whoever may export the project', () => {
    expect(
      keys(moreMenuItems({ version: 'v1', canExport: false, canGrant: true, reads: all })),
    ).toEqual([['permissions'], ['changelog', 'eventLog']])
  })

  it('drops a group left empty', () => {
    expect(keys(moreMenuItems({ version: '', canGrant: false, reads: all }))).toEqual([
      ['changelog', 'eventLog'],
    ])
  })

  it('ends with the delete of a draft, named by its version', () => {
    const groups = moreMenuItems({
      version: 'v2',
      canExport: true,
      canGrant: true,
      reads: all,
      deletes: 'version',
    })
    expect(keys(groups).at(-1)).toEqual(['delete'])
    expect(groups.at(-1)[0]).toMatchObject({ version: 'v2', project: false, danger: true })
  })

  it('deletes the project from its only version', () => {
    const [del] = moreMenuItems({
      version: 'v1',
      canExport: true,
      canGrant: false,
      reads: all,
      deletes: 'project',
    }).at(-1)
    expect(del).toMatchObject({ key: 'delete', project: true })
  })

  it('offers no delete where the version may not go', () => {
    const groups = moreMenuItems({
      version: 'v1',
      canExport: true,
      canGrant: true,
      reads: all,
      deletes: '',
    })
    expect(keys(groups).flat()).not.toContain('delete')
  })
})
