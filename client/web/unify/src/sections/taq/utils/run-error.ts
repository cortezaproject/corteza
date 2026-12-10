import type { TraceFrame } from '@/sections/taq/utils/trace-path'

/**
 * The text of a step's error as a trace frame carries it: `{ message }`, a
 * string, or a JSON string of `{ message }`. Null when the step did not fail,
 * '' when it failed without a message; never an object turned into text.
 */
export function frameErrorText(error: unknown): string | null {
  if (error === null || error === undefined || error === '') return null
  if (typeof error === 'string') {
    const trimmed = error.trim()
    if (trimmed.startsWith('{')) {
      try {
        const parsed = JSON.parse(trimmed)
        if (parsed && typeof parsed === 'object') return messageOf(parsed)
      } catch {
        /* not JSON: the string is the message */
      }
    }
    return error
  }
  if (typeof error === 'object') return messageOf(error)
  return String(error)
}

function messageOf(error: object): string {
  const message = (error as { message?: unknown }).message
  return typeof message === 'string' ? message : ''
}

/** The step a failed run stopped on: the last frame holding an error. */
export function failedFrame<F extends TraceFrame>(frames: F[] | null | undefined): F | null {
  const list = frames || []
  for (let i = list.length - 1; i >= 0; i--) {
    if (frameErrorText(list[i].error) !== null) return list[i]
  }
  return null
}

export interface RunErrorPhrases {
  /** "Step "{step}" failed: {message}" */
  step: (step: string, message: string) => string
  /** what an error without a message reads as */
  noMessage: string
}

/**
 * What a failed run's error says: the step it stopped on, by its label, with
 * that step's own error. A run with no failed step frame (refused before a
 * step ran, or its trace not kept) says the run's own error.
 */
export function describeRunError<F extends TraceFrame>(
  runError: string | null | undefined,
  frames: F[] | null | undefined,
  labelOf: (frame: F) => string,
  phrases: RunErrorPhrases,
): string {
  const frame = failedFrame(frames)
  if (!frame) return runError || phrases.noMessage
  const message = frameErrorText(frame.error) || phrases.noMessage
  return phrases.step(labelOf(frame) || frame.handle || frame.stepID || '', message)
}
