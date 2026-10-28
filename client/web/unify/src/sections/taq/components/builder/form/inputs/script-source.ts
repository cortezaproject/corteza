// The Script argument of a TAQ step: the source as shown in the step's form
// and preview, and the dry run the script editor sends to the server.

/** What an empty editor starts from. */
export const SCRIPT_TEMPLATE = `// Runs when the TAQ reaches this step. \`args\` holds the step's arguments,
// \`ctx\` the helpers listed under Helpers. What it returns is the step's result.
async function exec (args, ctx) {
  // const leads = await ctx.Compose.findRecords('Lead', 'status = "new"', { limit: 10 })
  // ctx.log.info('new leads', leads.length)
  return {}
}
`

/** How many lines the step's form shows of a script. */
export const PREVIEW_LINES = 6

/**
 * The first `count` lines of a script, trailing blank lines left out, and
 * whether there are more.
 */
export function previewLines(
  source: unknown,
  count = PREVIEW_LINES,
): { lines: string[]; more: boolean } {
  const text = typeof source === 'string' ? source.replace(/\s+$/, '') : ''
  if (!text.trim()) return { lines: [], more: false }

  const all = text.split(/\r?\n/)
  return { lines: all.slice(0, count), more: all.length > count }
}

/** The script's first line with something on it, trimmed; '' for none. */
export function firstLine(source: unknown): string {
  if (typeof source !== 'string') return ''
  return (
    source
      .split(/\r?\n/)
      .find(l => l.trim())
      ?.trim() ?? ''
  )
}

/**
 * Reads the test's arguments as typed: a JSON object, or nothing at all.
 * `error` is the parser's message, or `not-an-object` for valid JSON of
 * another shape.
 */
export function parseTestArgs(text: unknown): { args: Record<string, unknown>; error: string } {
  const trimmed = typeof text === 'string' ? text.trim() : ''
  if (!trimmed) return { args: {}, error: '' }

  let parsed: unknown
  try {
    parsed = JSON.parse(trimmed)
  } catch (e) {
    return { args: {}, error: (e as Error).message || 'invalid' }
  }

  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return { args: {}, error: 'not-an-object' }
  }
  return { args: parsed as Record<string, unknown>, error: '' }
}

/** A step's timeout in whole seconds, or undefined when it has none. */
export function timeoutSeconds(value: unknown): number | undefined {
  if (value === null || value === undefined || value === '') return undefined
  const n = Number(value)
  return Number.isInteger(n) && n > 0 ? n : undefined
}

export type TestRecord = {
  argument: string
  namespaceID: string
  moduleID: string
  recordID: string
}

export type ScriptTestRequest = {
  source: string
  args: Record<string, unknown>
  records: Record<string, { namespaceID: string; moduleID: string; recordID: string }>
  timeout?: number
  projectID?: string
}

/**
 * The body of `POST /automation/ng-automation/script/test`. A record goes in
 * only when it is picked and named; the project only when the TAQ has one.
 */
export function buildTestRequest({
  source,
  args,
  record,
  timeout,
  projectID,
}: {
  source: string
  args: Record<string, unknown>
  record?: Partial<TestRecord> | null
  timeout?: unknown
  projectID?: string
}): ScriptTestRequest {
  const request: ScriptTestRequest = { source, args, records: {} }

  const argument = record?.argument?.trim()
  if (argument && record?.namespaceID && record?.moduleID && record?.recordID) {
    request.records[argument] = {
      namespaceID: String(record.namespaceID),
      moduleID: String(record.moduleID),
      recordID: String(record.recordID),
    }
  }

  const seconds = timeoutSeconds(timeout)
  if (seconds) request.timeout = seconds

  if (projectID && projectID !== '0') request.projectID = projectID

  return request
}

export type ScriptTestOutcome = {
  status: 'completed' | 'failed'
  result: string
  logs: string[]
  error: string
  durationMs: number | null
}

/** A value as indented JSON, a string as itself; '' for nothing. */
export function formatResult(result: unknown): string {
  if (result === undefined || result === null) return ''
  if (typeof result === 'string') return result
  try {
    return JSON.stringify(result, null, 2)
  } catch {
    return String(result)
  }
}

/**
 * What a test answered. A script that threw comes back with `error` set, and
 * that is a failed run, not a failed request.
 */
export function testOutcome(response: unknown): ScriptTestOutcome {
  const r = (response && typeof response === 'object' ? response : {}) as Record<string, unknown>
  const error = r.error ? String(r.error) : ''
  const duration = Number(r.durationMs)

  return {
    status: error ? 'failed' : 'completed',
    result: error ? '' : formatResult(r.result),
    logs: Array.isArray(r.logs) ? r.logs.map(l => String(l)) : [],
    error,
    durationMs: r.durationMs === undefined || Number.isNaN(duration) ? null : duration,
  }
}
