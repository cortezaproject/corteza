// The pages the chat draws a tool result with, by the UI resource the tool
// links to. A result whose resource is not here is not drawn.

export const VIEW_RECORD_LOOKUP = 'ui://human/compose/record-lookup'
export const VIEW_RECORD_REPORT = 'ui://human/compose/record-report'
export const VIEW_SHOW = 'ui://human/system/view'

export const CHAT_VIEWS = new Set([VIEW_RECORD_LOOKUP, VIEW_RECORD_REPORT, VIEW_SHOW])

// How many of a reply's views are drawn before the rest fold away.
export const VIEWS_SHOWN = 3
