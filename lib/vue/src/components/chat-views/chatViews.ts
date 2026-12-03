import { LIST_HEADER_CELL_SMALL } from '../resource-list/listHeader'

// The pages the chat draws a tool result with, by the UI resource the tool
// links to. A result whose resource is not here is not drawn.

export const VIEW_RECORD_LOOKUP = 'ui://human/compose/record-lookup'
export const VIEW_RECORD_REPORT = 'ui://human/compose/record-report'
export const VIEW_CHART = 'ui://human/compose/chart'
export const VIEW_SHOW = 'ui://human/system/view'
export const VIEW_PROJECT_STATUS = 'ui://human/system/project-status'
export const VIEW_RUN = 'ui://human/automation/run'

export const CHAT_VIEWS = new Set([
  VIEW_RECORD_LOOKUP,
  VIEW_RECORD_REPORT,
  VIEW_CHART,
  VIEW_SHOW,
  VIEW_PROJECT_STATUS,
  VIEW_RUN,
])

// How many of a reply's views are drawn before the rest fold away.
export const VIEWS_SHOWN = 3

// A view table's column: its heading on one line, and a number column's
// cells and heading set right in tabular figures.
export function viewColumn(key: string, header: string, numeric = false) {
  return numeric
    ? {
        key,
        header,
        headerClass: 'whitespace-nowrap',
        bodyClass: 'text-end tabular-nums whitespace-nowrap',
        pt: { columnHeaderContent: 'justify-end' },
      }
    : { key, header, headerClass: 'whitespace-nowrap' }
}

// A view table's header cells look like a resource list's, in letters that
// fit the compact band.
export const VIEW_TABLE_PT = { column: { headerCell: { class: LIST_HEADER_CELL_SMALL } } }
