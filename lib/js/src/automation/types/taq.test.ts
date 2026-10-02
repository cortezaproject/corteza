import { expect } from 'chai'
import { NgAutomation } from './taq'

describe('NgAutomation projectID', () => {
  it('reads projectID from the payload and sends it back', () => {
    const a = new NgAutomation({ automationID: '1', projectID: '508584512737837057' })

    expect(a.projectID).to.equal('508584512737837057')
    expect(a.toJSON().projectID).to.equal('508584512737837057')
    expect(a.clone().projectID).to.equal('508584512737837057')
  })

  it('defaults to no project and keeps the other defaults', () => {
    const a = new NgAutomation()

    expect(a.projectID).to.equal('0')
    expect(a.enabled).to.equal(true)
    expect(a.toJSON().projectID).to.equal('0')
  })
})
