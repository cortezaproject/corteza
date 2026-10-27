import { Automation as AutomationAPI } from '../../api-clients'
import GeneratedAutomationHelper from './automation.gen'
import { IsTyped, Typed, Vars } from '../../automation'
import { IsHumanID } from '../../cast'
import { KV, extractID, isFresh } from './shared'

interface AutomationContext {
  AutomationAPI: AutomationAPI
}

interface RunTAQOptions {
  entryPoint?: string
}

/**
 * A value as plain JSON: a Date becomes its ISO 8601 string, everything else
 * keeps its JSON shape.
 */
function plain(v: unknown): unknown {
  if (v instanceof Date) {
    return v.toISOString()
  }

  if (Array.isArray(v)) {
    return v.map(plain)
  }

  if (v && typeof v === 'object') {
    const out: KV = {}
    Object.entries(v).forEach(([k, item]) => {
      if (item !== undefined) {
        out[k] = plain(item)
      }
    })
    return out
  }

  return v === undefined ? null : v
}

/**
 * What to call a TAQ in an error: the handle or ID it was named by.
 */
function taqLabel(taq: unknown): string {
  if (taq && typeof taq === 'object') {
    const { handle, automationID } = taq as KV
    return String(handle || automationID)
  }

  return String(taq)
}

/**
 * A plain value as the typed value an automation input takes.
 *
 * A value already typed passes through. An array or an object travels as plain
 * JSON under Array or Vars, and the server types its members: there a whole
 * number reads as Float.
 */
export function typedValue(v: unknown): Typed {
  if (v === null || v === undefined) {
    return { '@type': 'Any', '@value': null }
  }

  if (IsTyped(v)) {
    return v
  }

  if (v instanceof Date) {
    return { '@type': 'DateTime', '@value': plain(v) }
  }

  if (Array.isArray(v)) {
    return { '@type': 'Array', '@value': plain(v) }
  }

  switch (typeof v) {
    case 'string':
      return { '@type': 'String', '@value': v }
    case 'boolean':
      return { '@type': 'Boolean', '@value': v }
    case 'number':
      if (!Number.isFinite(v)) {
        throw new Error(`cannot pass ${v} to an automation`)
      }
      return { '@type': Number.isInteger(v) ? 'Integer' : 'Float', '@value': v }
    case 'bigint':
      return { '@type': 'Integer', '@value': v.toString() }
    case 'object':
      return { '@type': 'Vars', '@value': plain(v) }
  }

  throw new Error(`cannot pass a ${typeof v} to an automation`)
}

/**
 * Plain input, one value per name, as the typed variables an automation takes.
 */
export function typedVars(input: KV = {}): Vars {
  const out: Vars = {}
  Object.entries(input).forEach(([k, v]) => {
    if (v !== undefined) {
      out[k] = typedValue(v)
    }
  })
  return out
}

/**
 * AutomationHelper provides layer over Automation API and utilities that simplify automation script writing
 */
export default class AutomationHelper extends GeneratedAutomationHelper {
  constructor(ctx: AutomationContext) {
    super(ctx)
  }

  /**
   * Runs a TAQ and waits for it to finish
   *
   * Input is plain JSON, one value per input name of the trigger the run starts
   * from; it is typed on the way in. The run is the script's own, so it needs
   * the right to run the TAQ, and a disabled TAQ is refused.
   *
   * What comes back is the run itself — executionID, status, error, timings —
   * not the values the TAQ produced: the endpoint does not return those.
   *
   * @example
   * const run = await Automation.runTAQ('score-lead', { leadID: $record.recordID, boost: 2 })
   * log.info(run.executionID, run.status)
   *
   * @example
   * await Automation.runTAQ('weekly-digest', {}, { entryPoint: 'manual' })
   *
   * @param taq - TAQ ID, handle or NgAutomation object
   * @param input - input values by name
   * @param options.entryPoint - handle of the trigger to start from; the TAQ's first trigger when left out
   * @returns the run: executionID, status, error, startedAt, endedAt, duration, entryPoint
   * @throws when the TAQ is not found, or the run failed or was cancelled
   */
  async runTAQ(
    taq: string | { automationID: string },
    input: KV = {},
    { entryPoint }: RunTAQOptions = {},
  ): Promise<KV> {
    const automationID = await this.resolveTAQ(taq)

    const res = await this.AutomationAPI.ngAutomationExec({
      automationID,
      input: typedVars(input),
      entryPoint: entryPoint || undefined,
    })

    const status = res.status as string | undefined
    if (status === 'failed' || status === 'cancelled') {
      const err = new Error(
        `TAQ ${taqLabel(taq)} ${status}` + (res.error ? `: ${String(res.error)}` : ''),
      ) as Error & { [_: string]: unknown }
      err.status = status
      err.executionID = res.executionID
      throw err
    }

    return plain(res) as KV
  }

  /**
   * Resolves a TAQ ID, handle or object into its ID
   *
   * A handle is matched exactly, disabled TAQs included, so a disabled TAQ is
   * found and its run refused for what it is.
   *
   * @param taq - TAQ ID, handle or NgAutomation object
   * @throws when no TAQ, or more than one, has that handle
   */
  async resolveTAQ(taq: unknown): Promise<string> {
    const v = await taq

    if (v && typeof v === 'object') {
      const ID = extractID(v, 'automationID')
      if (!isFresh(ID)) {
        return ID
      }

      return this.resolveTAQ((v as KV).handle)
    }

    if (typeof v !== 'string' || v === '') {
      throw new Error('TAQ ID or handle expected')
    }

    if (IsHumanID(v)) {
      return v
    }

    const res = await this.AutomationAPI.ngAutomationList({ query: v, disabled: 1 })
    const set = ((res.set || []) as KV[]).filter(a => a.handle === v)

    if (set.length === 0) {
      throw new Error(`TAQ ${v} not found`)
    }

    if (set.length > 1) {
      throw new Error(`more than one TAQ has the handle ${v}; name it by ID`)
    }

    return extractID(set[0], 'automationID')
  }
}
