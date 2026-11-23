import { describe, expect, it } from 'vitest'
import { moreMenuItems } from './moreMenu'

const all = () => true
const keys = groups => groups.map(g => g.map(i => i.key))

describe('moreMenuItems', () => {
  it('lists the export, permissions with the project pages, then the logs', () => {
    expect(keys(moreMenuItems({ version: 'v1', canGrant: true, reads: all }))).toEqual([
      ['export'],
      ['permissions', 'members', 'labels'],
      ['changelog', 'eventLog'],
    ])
  })

  it('names the version it exports and where each page opens', () => {
    const [[exp], [, members], [changelog, eventLog]] = moreMenuItems({
      version: 'v2',
      canGrant: true,
      reads: all,
    })
    expect(exp.version).toBe('v2')
    expect(members).toMatchObject({
      stage: 'setup',
      section: 'members',
      labelKey: 'project.console.sections.members',
    })
    expect(changelog).toMatchObject({ stage: 'changelog', section: undefined })
    expect(eventLog).toMatchObject({ stage: 'manage', section: 'eventLog' })
  })

  it('offers permissions only to whoever may grant them', () => {
    const [, settings] = moreMenuItems({ version: 'v1', canGrant: false, reads: all })
    expect(settings.map(i => i.key)).toEqual(['members', 'labels'])
  })

  it('leaves out a page the roles do not let the viewer read', () => {
    const reads = area => area !== 'setup.labels' && area !== 'manage.eventLog'
    expect(keys(moreMenuItems({ version: 'v1', canGrant: false, reads }))).toEqual([
      ['export'],
      ['members'],
      ['changelog'],
    ])
  })

  it('drops a group left empty', () => {
    const reads = area => !area.startsWith('setup.')
    expect(keys(moreMenuItems({ version: '', canGrant: false, reads }))).toEqual([
      ['changelog', 'eventLog'],
    ])
  })
})
