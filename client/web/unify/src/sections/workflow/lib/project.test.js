import { describe, expect, it, vi } from 'vitest'
import { loadProjectStatus, lockWorkflow, projectLocked, routeProjectID } from './project'

describe('projectLocked', () => {
  it('locks every status but draft, and nothing outside a project', () => {
    expect(projectLocked('')).toBe(false)
    expect(projectLocked('draft')).toBe(false)
    expect(projectLocked('active')).toBe(true)
    expect(projectLocked('deprecated')).toBe(true)
    expect(projectLocked('unknown')).toBe(true)
  })
})

describe('loadProjectStatus', () => {
  it('asks nothing for a workflow outside a project', async () => {
    const api = { projectRead: vi.fn() }
    expect(await loadProjectStatus(api, '0')).toBe('')
    expect(await loadProjectStatus(api, undefined)).toBe('')
    expect(api.projectRead).not.toHaveBeenCalled()
  })

  it('reads the project status', async () => {
    const api = { projectRead: vi.fn().mockResolvedValue({ status: 'active' }) }
    expect(await loadProjectStatus(api, '42')).toBe('active')
    expect(api.projectRead).toHaveBeenCalledWith({ projectID: '42' })
  })

  it('counts a project that cannot be read as locked', async () => {
    const api = { projectRead: vi.fn().mockRejectedValue(new Error('denied')) }
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const status = await loadProjectStatus(api, '42')
    expect(projectLocked(status)).toBe(true)
  })
})

describe('lockWorkflow', () => {
  it('turns off every write flag', () => {
    const wf = lockWorkflow({
      canUpdateWorkflow: true,
      canDeleteWorkflow: true,
      canUndeleteWorkflow: true,
      canManageWorkflowTriggers: true,
      canExecuteWorkflow: true,
    })

    expect(wf).toEqual({
      canUpdateWorkflow: false,
      canDeleteWorkflow: false,
      canUndeleteWorkflow: false,
      canManageWorkflowTriggers: false,
      canExecuteWorkflow: true,
    })
  })
})

describe('routeProjectID', () => {
  it('reads the project from the query', () => {
    expect(routeProjectID({ projectID: '508584512737837057' })).toBe('508584512737837057')
    expect(routeProjectID({ projectID: '0' })).toBe('')
    expect(routeProjectID({})).toBe('')
    expect(routeProjectID()).toBe('')
  })
})
