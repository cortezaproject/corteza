import { describe, expect, it } from 'vitest'

import { describeRunError, failedFrame, frameErrorText } from './run-error'

const phrases = {
  step: (step: string, message: string) => `Step "${step}" failed: ${message}`,
  noMessage: 'no message',
}

describe('frameErrorText', () => {
  it('reads the message of an error object, a string and a JSON string', () => {
    expect(frameErrorText({ message: 'user not found', meta: { type: 'notFound' } })).toBe(
      'user not found',
    )
    expect(frameErrorText('boom')).toBe('boom')
    expect(frameErrorText('{"message":"from json"}')).toBe('from json')
  })

  it('gives an error without a message as empty text, never as an object', () => {
    expect(frameErrorText({})).toBe('')
    expect(frameErrorText({ message: '' })).toBe('')
    expect(frameErrorText({ meta: { type: 'internal' } })).toBe('')
    expect(frameErrorText('{}')).toBe('')
  })

  it('is null for a step that did not fail', () => {
    expect(frameErrorText(undefined)).toBeNull()
    expect(frameErrorText(null)).toBeNull()
    expect(frameErrorText('')).toBeNull()
  })
})

describe('describeRunError', () => {
  const frames = [
    { stepID: '0', handle: 't1', kind: 'trigger' },
    { stepID: '1', handle: 'step_1', kind: 'function', error: { message: 'user not found' } },
  ]

  it('names the failed step by its label, with its own error', () => {
    const labels: Record<string, string> = { step_1: 'Notify the owner' }
    expect(
      describeRunError(
        'runtime: step failed: "1": user not found',
        frames,
        f => labels[f.handle!],
        phrases,
      ),
    ).toBe('Step "Notify the owner" failed: user not found')
  })

  it("falls back to the frame's handle, and to the no-message text", () => {
    expect(
      describeRunError('x', [{ stepID: '2', handle: 'step_2', error: {} }], () => '', phrases),
    ).toBe('Step "step_2" failed: no message')
  })

  it("says the run's own error when no step frame failed", () => {
    expect(describeRunError('resolve inputs: …', [frames[0]], () => 'x', phrases)).toBe(
      'resolve inputs: …',
    )
    expect(describeRunError('', [], () => 'x', phrases)).toBe('no message')
  })

  it('takes the last failed frame', () => {
    const both = [
      { handle: 'a', error: 'first' },
      { handle: 'b', error: 'second' },
    ]
    expect(failedFrame(both)?.handle).toBe('b')
  })
})
