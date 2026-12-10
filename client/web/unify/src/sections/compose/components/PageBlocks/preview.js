import { inject } from 'vue'

// Whether a block is drawn in the page builder's preview card. There its
// clicks reach it (drill-down, sorting, paging, tabs), but nothing that
// changes data is offered: each block takes away its own writing controls.
// Provided by BlockPreview, so it reaches nested blocks (Tabs) and the record
// lists a drill-down opens.
export const BLOCK_PREVIEW = 'blockPreview'

export function useBlockPreview() {
  return inject(BLOCK_PREVIEW, false) === true
}

// A record list's options with every writing control taken away: adding,
// importing, selecting (and with it bulk edit, delete and the selection
// buttons), inline editing, the row menu's writes, and opening a record.
export const PREVIEW_RECORD_LIST_OPTIONS = Object.freeze({
  hideAddButton: true,
  hideImportButton: true,
  hideRecordEditButton: true,
  hideRecordCloneButton: true,
  hideRecordReminderButton: true,
  hideRecordPermissionsButton: true,
  hideRecordDeleteButton: true,
  hideRecordViewButton: true,
  selectable: false,
  selectionButtons: [],
  editable: false,
  inlineRecordEditEnabled: false,
  bulkRecordEditEnabled: false,
  recordDisplayOption: 'doNothing',
})
