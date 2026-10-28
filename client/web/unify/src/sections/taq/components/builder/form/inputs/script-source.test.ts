import { describe, it, expect } from 'vitest'
import {
  SCRIPT_TEMPLATE,
  buildTestRequest,
  firstLine,
  formatResult,
  parseTestArgs,
  previewLines,
  testOutcome,
  timeoutSeconds,
} from './script-source'

// The Script argument of a scriptRun step: what the form and the preview show
// of the source, and the dry run the script editor sends.

describe('previewLines', () => {
  it('shows the first six lines and says there are more', () => {
    const source = Array.from({ length: 9 }, (_, i) => `line ${i + 1}`).join('\n')
    expect(previewLines(source)).toEqual({
      lines: ['line 1', 'line 2', 'line 3', 'line 4', 'line 5', 'line 6'],
      more: true,
    })
  })

  it('leaves trailing blank lines out of the count', () => {
    expect(previewLines('a\nb\n\n\n')).toEqual({ lines: ['a', 'b'], more: false })
  })

  it('keeps blank lines inside the script', () => {
    expect(previewLines('a\n\nb').lines).toEqual(['a', '', 'b'])
  })

  it('has nothing to show for an empty or missing source', () => {
    expect(previewLines('')).toEqual({ lines: [], more: false })
    expect(previewLines('  \n ')).toEqual({ lines: [], more: false })
    expect(previewLines(null)).toEqual({ lines: [], more: false })
  })
})

describe('firstLine', () => {
  it('is the first line with something on it, trimmed', () => {
    expect(firstLine('\n\n  async function exec (args, ctx) {\n}')).toBe(
      'async function exec (args, ctx) {',
    )
  })

  it('is empty for no script', () => {
    expect(firstLine('')).toBe('')
    expect(firstLine(undefined)).toBe('')
    expect(firstLine(42)).toBe('')
  })
})

describe('parseTestArgs', () => {
  it('reads a JSON object', () => {
    expect(parseTestArgs('{ "name": "Ana", "n": 2 }')).toEqual({
      args: { name: 'Ana', n: 2 },
      error: '',
    })
  })

  it('reads nothing typed as no arguments', () => {
    expect(parseTestArgs('  ')).toEqual({ args: {}, error: '' })
  })

  it("keeps the parser's message for broken JSON", () => {
    const { args, error } = parseTestArgs('{ name: ')
    expect(args).toEqual({})
    expect(error).not.toBe('')
    expect(error).not.toBe('not-an-object')
  })

  it.each(['[1, 2]', '"text"', '3', 'null'])('refuses %s, which is not an object', text => {
    expect(parseTestArgs(text)).toEqual({ args: {}, error: 'not-an-object' })
  })
})

describe('timeoutSeconds', () => {
  it.each([
    [5, 5],
    ['12', 12],
    [null, undefined],
    ['', undefined],
    [0, undefined],
    [-3, undefined],
    [2.5, undefined],
    ['soon', undefined],
  ])('reads %j as %j', (value, seconds) => {
    expect(timeoutSeconds(value)).toBe(seconds)
  })
})

describe('buildTestRequest', () => {
  const record = { argument: 'lead', namespaceID: '10', moduleID: '20', recordID: '30' }

  it('sends the source, the arguments and a picked record under its argument name', () => {
    expect(
      buildTestRequest({ source: 'S', args: { a: 1 }, record, timeout: '7', projectID: '99' }),
    ).toEqual({
      source: 'S',
      args: { a: 1 },
      records: { lead: { namespaceID: '10', moduleID: '20', recordID: '30' } },
      timeout: 7,
      projectID: '99',
    })
  })

  it('leaves out a record that is not picked or not named', () => {
    expect(
      buildTestRequest({ source: 'S', args: {}, record: { ...record, recordID: '' } }).records,
    ).toEqual({})
    expect(
      buildTestRequest({ source: 'S', args: {}, record: { ...record, argument: ' ' } }).records,
    ).toEqual({})
    expect(buildTestRequest({ source: 'S', args: {}, record: null }).records).toEqual({})
  })

  it('leaves out a timeout the step does not set and a project the TAQ does not have', () => {
    const request = buildTestRequest({ source: 'S', args: {}, timeout: null, projectID: '0' })
    expect(request).not.toHaveProperty('timeout')
    expect(request).not.toHaveProperty('projectID')
  })

  it('trims the argument name', () => {
    expect(
      Object.keys(
        buildTestRequest({ source: 'S', args: {}, record: { ...record, argument: ' lead ' } })
          .records,
      ),
    ).toEqual(['lead'])
  })
})

describe('testOutcome', () => {
  it('reads a run that returned as completed, with its result as JSON', () => {
    expect(
      testOutcome({ result: { ok: true }, logs: ['hello'], durationMs: 12, dryRun: true }),
    ).toEqual({
      status: 'completed',
      result: '{\n  "ok": true\n}',
      logs: ['hello'],
      error: '',
      durationMs: 12,
    })
  })

  it('reads a script that threw as failed, keeping its logs', () => {
    expect(testOutcome({ error: 'boom', logs: ['before'], durationMs: 3 })).toEqual({
      status: 'failed',
      result: '',
      logs: ['before'],
      error: 'boom',
      durationMs: 3,
    })
  })

  it('copes with an empty answer', () => {
    expect(testOutcome(undefined)).toEqual({
      status: 'completed',
      result: '',
      logs: [],
      error: '',
      durationMs: null,
    })
  })
})

describe('formatResult', () => {
  it('shows a string as itself and nothing as empty', () => {
    expect(formatResult('done')).toBe('done')
    expect(formatResult(null)).toBe('')
    expect(formatResult(0)).toBe('0')
  })
})

describe('SCRIPT_TEMPLATE', () => {
  it('is a commented exec function that returns an object', () => {
    expect(SCRIPT_TEMPLATE).toMatch(/^\/\//)
    expect(SCRIPT_TEMPLATE).toContain('async function exec (args, ctx) {')
    expect(SCRIPT_TEMPLATE).toContain('return {}')
  })
})
