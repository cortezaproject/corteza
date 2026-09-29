import { describe, expect, it, vi } from 'vitest'
import { autosaveGuard, useAutosave } from './useAutosave'

// A save the test resolves or rejects by hand, recording what each call wrote.
const harness = (initial = { title: 'A' }) => {
  const record = { ...initial }
  const writes = []
  const pending = []
  const save = vi.fn(() => {
    writes.push({ ...record })
    return new Promise((resolve, reject) => pending.push({ resolve, reject }))
  })
  const autosave = useAutosave({
    snapshot: () => (record.title ? JSON.stringify(record) : null),
    save,
    onError: vi.fn(),
  })
  autosave.reset()
  const settle = async (how = 'resolve', value) => {
    await Promise.resolve()
    pending.shift()[how](value)
    await new Promise(r => setTimeout(r))
  }
  return { record, writes, save, autosave, settle }
}

const tick = () => new Promise(r => setTimeout(r))

describe('useAutosave', () => {
  it('writes nothing when the record matches what was last saved', async () => {
    const { record, save, autosave } = harness()
    expect(await autosave.request()).toBe(true)
    record.title = 'B'
    record.title = 'A'
    await autosave.request()
    expect(save).not.toHaveBeenCalled()
    expect(autosave.status.value).toBe('idle')
  })

  it('writes nothing while the record lacks what a save needs', async () => {
    const { record, save, autosave } = harness({ title: '' })
    record.body = 'text'
    await autosave.request()
    expect(save).not.toHaveBeenCalled()
    record.title = 'Named'
    const done = autosave.request()
    await tick()
    expect(save).toHaveBeenCalledTimes(1)
    expect(done).toBeInstanceOf(Promise)
  })

  // Three edits land while the first save runs: one more save follows it,
  // carrying the last of them, and nothing after that.
  it('keeps one save in flight and coalesces edits made meanwhile into one', async () => {
    const { record, writes, save, autosave, settle } = harness()
    record.title = 'B'
    autosave.request()
    await tick()
    expect(autosave.status.value).toBe('saving')
    record.title = 'C'
    autosave.request()
    record.title = 'D'
    autosave.request()
    autosave.request()
    await tick()
    expect(save).toHaveBeenCalledTimes(1)
    await settle()
    expect(save).toHaveBeenCalledTimes(2)
    await settle()
    expect(save).toHaveBeenCalledTimes(2)
    expect(writes.map(w => w.title)).toEqual(['B', 'D'])
    expect(autosave.status.value).toBe('saved')
    expect(autosave.savedAt.value).toBeInstanceOf(Date)
  })

  it('reports a failed save, keeps the edit pending and writes it on retry', async () => {
    const { record, save, autosave, settle } = harness()
    record.title = 'B'
    const first = autosave.request()
    await settle('reject', new Error('stale'))
    expect(await first).toBe(false)
    expect(autosave.status.value).toBe('error')
    expect(autosave.error.value.message).toBe('stale')
    expect(autosave.changed()).toBe(true)

    const retried = autosave.retry()
    await settle()
    expect(await retried).toBe(true)
    expect(save).toHaveBeenCalledTimes(2)
    expect(autosave.status.value).toBe('saved')
    expect(autosave.error.value).toBeNull()
  })

  // A failure does not chain into the edits queued behind it.
  it('does not retry by itself after a failure', async () => {
    const { record, save, autosave, settle } = harness()
    record.title = 'B'
    autosave.request()
    await tick()
    record.title = 'C'
    const queued = autosave.request()
    await settle('reject', new Error('down'))
    expect(await queued).toBe(false)
    expect(save).toHaveBeenCalledTimes(1)
  })

  it('flushes the pending edit, waiting out a save already running', async () => {
    const { record, writes, autosave, settle } = harness()
    record.title = 'B'
    autosave.request()
    await tick()
    record.title = 'C'
    const flushed = autosave.flush()
    await settle()
    await settle()
    expect(await flushed).toBe(true)
    expect(writes.map(w => w.title)).toEqual(['B', 'C'])
    expect(autosave.changed()).toBe(false)
  })

  it('runs another write in turn and counts its state as saved', async () => {
    const { record, save, autosave, settle } = harness()
    record.title = 'B'
    autosave.request()
    await tick()
    const task = vi.fn(() => Promise.resolve())
    const done = autosave.exclusive(task)
    await tick()
    expect(task).not.toHaveBeenCalled()
    await settle()
    expect(await done).toBe(true)
    expect(task).toHaveBeenCalledTimes(1)
    record.title = 'B'
    await autosave.request()
    expect(save).toHaveBeenCalledTimes(1)
  })
})

describe('autosaveGuard', () => {
  const leavingRecord = (to, from) => to.query.record !== from.query.record
  const route = record => ({ query: record ? { record } : {} })

  it('writes the pending edit before the record is left', async () => {
    const { record, writes, autosave, settle } = harness()
    const guard = autosaveGuard(autosave, leavingRecord)
    record.title = 'B'
    const going = guard(route(null), route('1'))
    await settle()
    expect(await going).toBe(true)
    expect(writes.map(w => w.title)).toEqual(['B'])
  })

  it('lets a move that keeps the record open through untouched', async () => {
    const { record, save, autosave } = harness()
    record.title = 'B'
    const guard = autosaveGuard(autosave, leavingRecord)
    expect(await guard(route('1'), route('1'))).toBe(true)
    expect(save).not.toHaveBeenCalled()
  })

  // The first leave after a failed write stays, so the error is seen; the
  // next one goes.
  it('holds a leave once when the write fails', async () => {
    const { record, autosave, settle } = harness()
    const guard = autosaveGuard(autosave)
    record.title = 'B'
    const first = guard(route(null), route('1'))
    await settle('reject', new Error('down'))
    expect(await first).toBe(false)
    const second = guard(route(null), route('1'))
    await settle('reject', new Error('down'))
    expect(await second).toBe(true)
  })
})
