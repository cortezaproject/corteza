import { useUnsavedGuard as useLeaveGuard } from '@planetcrust/human-vue'
import { leavesItem } from '../config/sectionBodies'

// Asks before a navigation takes away an item open in the pane while `dirty`
// holds: back, another section, another item. The dialog is lib's one leave
// dialog; only the message is the console's.
export function useUnsavedGuard(dirty) {
  useLeaveGuard({
    isDirty: dirty,
    messageKey: 'project.console.panel.discardMessage',
    leaves: leavesItem,
  })
}
