import { describe, expect, it } from 'vitest'
import { moreMenuItems } from './moreMenu'

const all = () => true
const keys = groups => groups.map(g => g.map(i => i.key))

describe('moreMenuItems', () => {
  it('lists the export, permissions, then the logs', () => {
    expect(keys(moreMenuItems({ version: 'v1', canGrant: true, reads: all }))).toEqual([
      ['export'],
      ['permissions'],
      ['changelog', 'eventLog'],
    ])
  })

  it('names the version it exports and where each page opens', () => {
    const [[exp], , [changelog, eventLog]] = moreMenuItems({
      version: 'v2',
      canGrant: true,
      reads: all,
    })
    expect(exp.version).toBe('v2')
    expect(changelog).toMatchObject({ stage: 'changelog', section: undefined })
    expect(eventLog).toMatchObject({ stage: 'manage', section: 'eventLog' })
  })

  it('offers permissions only to whoever may grant them', () => {
    expect(keys(moreMenuItems({ version: 'v1', canGrant: false, reads: all }))).toEqual([
      ['export'],
      ['changelog', 'eventLog'],
    ])
  })

  it('leaves out a page the roles do not let the viewer read', () => {
    const reads = area => area !== 'manage.eventLog'
    expect(keys(moreMenuItems({ version: 'v1', canGrant: false, reads }))).toEqual([
      ['export'],
      ['changelog'],
    ])
  })

  it('drops a group left empty', () => {
    expect(keys(moreMenuItems({ version: '', canGrant: false, reads: all }))).toEqual([
      ['changelog', 'eventLog'],
    ])
  })
})
