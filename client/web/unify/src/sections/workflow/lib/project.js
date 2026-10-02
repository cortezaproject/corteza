// A workflow's project version and what it allows.

// A workflow of a project version that is not a draft is read-only; '' is a
// workflow outside any project.
export const projectLocked = status => !!status && status !== 'draft'

// Reads the status of a workflow's project: '' for none, 'unknown' for a
// project that cannot be read, which counts as locked.
export async function loadProjectStatus($SystemAPI, projectID) {
  if (!projectID || projectID === '0') return ''

  try {
    const project = await $SystemAPI.projectRead({ projectID })
    return project?.status || 'unknown'
  } catch (e) {
    console.error('Failed to load the workflow project:', e)
    return 'unknown'
  }
}

// Turns off every write a workflow's flags allow.
export function lockWorkflow(wf) {
  wf.canUpdateWorkflow = false
  wf.canDeleteWorkflow = false
  wf.canUndeleteWorkflow = false
  wf.canManageWorkflowTriggers = false
  return wf
}

// The project a new workflow is created in, from the editor route's query.
export function routeProjectID(query = {}) {
  const id = query.projectID
  return id && id !== '0' ? String(id) : ''
}
