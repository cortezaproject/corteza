import { describe, expect, it } from 'vitest'
import {
  consoleRun,
  formatResult,
  lastRunsByScript,
  manualTargets,
  modeEvents,
  modeTargets,
  parseArgs,
  recordConstraints,
  recordValueRows,
  scriptModes,
  scriptRoute,
  scriptRunDuration,
  scriptRunSeverity,
} from './script-runs'

const SERVER = '/server-scripts/ext/Activate.js:default'

const manualRecord = {
  name: SERVER,
  triggers: [
    {
      eventTypes: ['onManual'],
      resourceTypes: ['compose:record'],
      constraints: [
        { name: 'module', value: ['agent-contact'] },
        { name: 'namespace', value: ['agent-sandbox'] },
      ],
    },
  ],
}

describe('script runs', () => {
  it('keeps the newest run of each script, whatever order the runs came in', () => {
    const last = lastRunsByScript([
      { runID: '1', script: 'a', createdAt: '2026-10-27T10:00:00Z' },
      { runID: '2', script: 'b', createdAt: '2026-10-27T09:00:00Z' },
      { runID: '3', script: 'a', createdAt: '2026-10-27T11:00:00Z' },
      { runID: '4', createdAt: '2026-10-27T12:00:00Z' },
    ])
    expect(last.get('a').runID).toBe('3')
    expect(last.get('b').runID).toBe('2')
    expect(last.size).toBe(2)
    expect(lastRunsByScript(undefined).size).toBe(0)
  })

  it('tones completed, failed and aborted runs, an unknown status neutrally', () => {
    expect(scriptRunSeverity('completed')).toBe('success')
    expect(scriptRunSeverity('failed')).toBe('danger')
    expect(scriptRunSeverity('aborted')).toBe('warn')
    expect(scriptRunSeverity('running')).toBe('secondary')
  })

  it('times a stored run by its timestamps and a summary by its milliseconds', () => {
    expect(
      scriptRunDuration({
        createdAt: '2026-10-27T10:00:00Z',
        completedAt: '2026-10-27T10:00:01.500Z',
      }),
    ).toBe('1.5 s')
    expect(scriptRunDuration({ durationMs: 510 })).toBe('510 ms')
    expect(scriptRunDuration({ durationMs: 0 })).toBe('0 ms')
    expect(scriptRunDuration(null)).toBe('')
  })

  it('reads what a manual trigger runs against', () => {
    expect(manualTargets(manualRecord)).toEqual(['record'])
    expect(
      manualTargets({
        triggers: [
          { eventTypes: ['onManual'], resourceTypes: ['system', 'compose:record'] },
          { eventTypes: ['onInterval'], resourceTypes: ['system'] },
        ],
      }),
    ).toEqual(['system', 'record'])
    expect(
      manualTargets({ triggers: [{ eventTypes: ['onInterval'], resourceTypes: ['system'] }] }),
    ).toEqual([])
    expect(
      manualTargets({
        triggers: [{ eventTypes: ['onManual'], resourceTypes: ['compose:module'] }],
      }),
    ).toEqual([])
    expect(manualTargets({ triggers: null })).toEqual([])
  })

  it('offers Run only through a manual trigger and Test only when allowed, never for a client script', () => {
    expect(scriptModes(manualRecord, { canTest: true })).toEqual(['run', 'test'])
    expect(scriptModes(manualRecord, { canTest: false })).toEqual(['run'])

    const interval = {
      name: '/server-scripts/ext/Tick.js:default',
      triggers: [{ eventTypes: ['onInterval'], resourceTypes: ['system'] }],
    }
    expect(scriptModes(interval, { canTest: true })).toEqual(['test'])
    expect(scriptModes(interval, { canTest: false })).toEqual([])

    const client = { ...manualRecord, name: '/client-scripts/compose/ext/Greet.js:default' }
    expect(scriptModes(client, { canTest: true })).toEqual([])
  })

  it('runs against what the trigger names, tests against either', () => {
    expect(modeTargets(manualRecord, 'run')).toEqual(['record'])
    expect(modeTargets(manualRecord, 'test')).toEqual(['system', 'record'])
  })

  it('hands a run the manual event and a test any event of its target', () => {
    expect(modeEvents('run', 'record')).toEqual(['onManual'])
    expect(modeEvents('test', 'system')).toEqual(['onManual', 'onInterval', 'onTimestamp'])
    expect(modeEvents('test', 'record')).toEqual([
      'onManual',
      'beforeCreate',
      'beforeUpdate',
      'beforeDelete',
      'afterCreate',
      'afterUpdate',
      'afterDelete',
    ])
    expect(modeEvents('test', '')).toEqual([])
  })

  it('reads the namespace and module a record trigger narrows to by equality', () => {
    expect(recordConstraints(manualRecord)).toEqual({
      namespace: 'agent-sandbox',
      module: 'agent-contact',
    })
    expect(
      recordConstraints({
        triggers: [
          {
            resourceTypes: ['compose:record'],
            constraints: [
              { name: 'namespace', op: 'like', value: ['agent-%'] },
              { name: 'module', value: ['a', 'b'] },
            ],
          },
        ],
      }),
    ).toEqual({ namespace: '', module: '' })
    expect(recordConstraints({})).toEqual({ namespace: '', module: '' })
  })

  it('reads typed arguments as a JSON object, nothing typed as none', () => {
    expect(parseArgs('')).toEqual({ args: undefined, error: '' })
    expect(parseArgs('  ')).toEqual({ args: undefined, error: '' })
    expect(parseArgs('{"a": 1}')).toEqual({ args: { a: 1 }, error: '' })
    expect(parseArgs('[1]').error).toBe('not-an-object')
    expect(parseArgs('3').error).toBe('not-an-object')
    expect(parseArgs('null').error).toBe('not-an-object')
    expect(parseArgs('{a').error).not.toBe('')
  })

  it('indents a result whether it came as a JSON string or as a value', () => {
    expect(formatResult('{"a":1}')).toBe('{\n  "a": 1\n}')
    expect(formatResult({ a: 1 })).toBe('{\n  "a": 1\n}')
    expect(formatResult('not json')).toBe('not json')
    expect(formatResult('')).toBe('')
    expect(formatResult(null)).toBe('')
  })

  it('puts a multi-value field on one row', () => {
    expect(
      recordValueRows({
        values: [
          { name: 'tags', value: 'a' },
          { name: 'status', value: 'active' },
          { name: 'tags', value: 'b' },
          { name: 'note', value: '' },
        ],
      }),
    ).toEqual([
      { name: 'tags', value: 'a, b' },
      { name: 'status', value: 'active' },
      { name: 'note', value: '' },
    ])
    expect(recordValueRows(null)).toEqual([])
  })

  it('fills a run summary in from the request that made it', () => {
    const run = consoleRun(
      { runID: '9', status: 'failed', logs: ['a', 'b'], error: 'boom', durationMs: 20 },
      { script: SERVER, kind: 'test', eventType: 'onInterval', resourceType: 'system', result: {} },
    )
    expect(run).toMatchObject({
      runID: '9',
      script: SERVER,
      kind: 'test',
      status: 'failed',
      eventType: 'onInterval',
      resourceType: 'system',
      logs: ['a', 'b'],
      error: 'boom',
      duration: '20 ms',
      result: '{}',
    })

    const stored = consoleRun({ runID: '1', kind: 'event', result: '{"x":true}', logs: null })
    expect(stored.kind).toBe('event')
    expect(stored.logs).toEqual([])
    expect(stored.result).toBe('{\n  "x": true\n}')
    expect(consoleRun(null)).toBeNull()
  })

  it('links a script page, a run selected when given', () => {
    expect(scriptRoute(SERVER)).toEqual({
      name: 'automation.scripts.detail',
      params: { script: SERVER },
      query: {},
    })
    expect(scriptRoute(SERVER, '5').query).toEqual({ run: '5' })
  })
})
