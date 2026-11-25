import { expect } from 'chai'
import { Project } from './project'

describe('system/types/project.ts', () => {
  describe('viewer', () => {
    it('keeps what a listed row says its menu offers', () => {
      const p = new Project({
        projectID: '1',
        viewer: { deletes: 'version', readsAll: false, reads: ['manage.eventLog'] },
      })
      expect(p.viewer).to.deep.equal({
        deletes: 'version',
        readsAll: false,
        reads: ['manage.eventLog'],
      })
    })

    it('keeps the viewer when a later payload carries none', () => {
      const p = new Project({ projectID: '1', viewer: { deletes: '', readsAll: true, reads: [] } })
      p.apply({ projectID: '1', handle: 'renamed' })
      expect(p.viewer?.readsAll).to.equal(true)
      expect(p.handle).to.equal('renamed')
    })

    it('has none on a row listed without it', () => {
      expect(new Project({ projectID: '1' }).viewer).to.equal(undefined)
    })
  })
})
