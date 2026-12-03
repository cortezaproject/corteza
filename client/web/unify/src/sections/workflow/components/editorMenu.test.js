import { describe, it, expect } from 'vitest'
import { editorMenuActions } from './editorMenu'

describe('editorMenuActions', () => {
  it('offers export and permissions for a saved workflow outside a project', () => {
    expect(
      editorMenuActions({ workflowID: '12', canGrant: true, canExportWorkflow: true }),
    ).toEqual(['export', 'permissions'])
  })

  it('leaves export out for a workflow of a project', () => {
    expect(
      editorMenuActions({
        workflowID: '12',
        projectID: '7',
        canGrant: true,
        canExportWorkflow: true,
      }),
    ).toEqual(['permissions'])
  })

  it('leaves permissions out for someone who may not grant', () => {
    expect(
      editorMenuActions({ workflowID: '12', projectID: '0', canExportWorkflow: true }),
    ).toEqual(['export'])
  })

  it('leaves export out for someone who may not export the workflow', () => {
    expect(editorMenuActions({ workflowID: '12', canGrant: true })).toEqual(['permissions'])
  })

  it('offers nothing for a workflow not saved yet', () => {
    expect(editorMenuActions({ workflowID: '0', canGrant: true })).toEqual([])
    expect(editorMenuActions(undefined)).toEqual([])
  })
})
