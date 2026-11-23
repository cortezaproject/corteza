import { mayExportWorkflow } from '@/components/transfer/transferKinds'

// The actions the editor's menu offers for a workflow, in order: export for a
// saved one outside a project, permissions for one the person may grant on.
export function editorMenuActions(workflow) {
  const saved = !!workflow?.workflowID && workflow.workflowID !== '0'
  if (!saved) return []
  const actions = []
  if (mayExportWorkflow(workflow)) actions.push('export')
  if (workflow.canGrant) actions.push('permissions')
  return actions
}
