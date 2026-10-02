import { expect } from 'chai'
import { Workflow } from './workflow'

// The REST payload's can* block is the only thing telling the webapp which
// controls a user may operate. A flag the model does not declare is dropped in
// Apply() and reads false for everyone, so each one the server sends has to
// round-trip.
describe('Workflow permission flags', () => {
  const flags = [
    'canGrant',
    'canUpdateWorkflow',
    'canDeleteWorkflow',
    'canUndeleteWorkflow',
    'canExecuteWorkflow',
    'canManageWorkflowTriggers',
    'canManageWorkflowSessions',
  ] as const

  it('carries every can* flag the REST payload sends', () => {
    const wf = new Workflow(
      Object.fromEntries(flags.map(f => [f, true])) as Record<string, boolean>,
    )

    for (const f of flags) {
      expect(wf[f], f).to.equal(true)
    }
  })

  it('defaults every can* flag to false when the payload omits it', () => {
    const wf = new Workflow({})

    for (const f of flags) {
      expect(wf[f], f).to.equal(false)
    }
  })
})

describe('Workflow projectID', () => {
  it('reads projectID from the payload and keeps it on a copy', () => {
    const wf = new Workflow({
      workflowID: '1',
      projectID: '508584512737837057',
      steps: [],
      paths: [],
      issues: [],
      scope: {},
    })

    expect(wf.projectID).to.equal('508584512737837057')
    expect(new Workflow(wf).projectID).to.equal('508584512737837057')
  })

  it('defaults to no project', () => {
    expect(new Workflow().projectID).to.equal('0')
  })
})
