// A tool result as a view reads it: the shape an MCP Apps host hands its page,
// and what the chat builds from a saved or streamed result.

export type ToolResultLike = {
  structuredContent?: Record<string, unknown>
  _meta?: Record<string, unknown>
}

// The result _meta key the server puts a view's own data under.
export const viewDataKey = 'human.dev/view'

// A result the chat keeps: its text as the model read it, and its view.
export type ChatToolView = {
  resource: string
  data?: unknown
  result: string
}

// The result a chat view draws from what the model read. The text may open
// with a bracketed note line ("[PARTIAL DATA: …]") the runtime added; the JSON
// object after it is the result. Anything that is not an object draws nothing.
export function resultOf(view: ChatToolView): ToolResultLike | undefined {
  let text = (view.result || '').trim()
  while (text.startsWith('[')) {
    const end = text.indexOf('\n')
    if (end < 0 || !text.slice(0, end).trimEnd().endsWith(']')) break
    text = text.slice(end + 1).trim()
  }
  if (!text.startsWith('{')) return undefined

  try {
    const data = JSON.parse(text)
    if (!data || typeof data !== 'object' || Array.isArray(data)) return undefined
    const out: ToolResultLike = { structuredContent: data }
    if (view.data !== undefined) out._meta = { [viewDataKey]: view.data }
    return out
  } catch {
    return undefined
  }
}
