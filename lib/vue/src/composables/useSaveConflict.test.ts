import { describe, it, expect, vi } from 'vitest'
import { ref } from 'vue'
import { useSaveConflict, isStaleError } from './useSaveConflict'

const stale = () => Object.assign(new Error('changed by someone else'), { type: 'staleData' })

describe('useSaveConflict', () => {
  it('sends the stamp the resource was loaded with, as ISO 8601', async () => {
    const save = vi.fn().mockResolvedValue({ ok: true })
    const stamp = ref<Date | string | undefined>(new Date('2026-10-20T10:26:39.000Z'))
    const sc = useSaveConflict({ stamp, save, reload: () => {} })

    expect(await sc.run()).toEqual({ ok: true })
    expect(save).toHaveBeenLastCalledWith('2026-10-20T10:26:39.000Z')

    stamp.value = '2026-10-20T12:26:39+02:00'
    await sc.run()
    expect(save).toHaveBeenLastCalledWith('2026-10-20T10:26:39.000Z')

    stamp.value = undefined
    await sc.run()
    expect(save).toHaveBeenLastCalledWith(undefined)
  })

  it('turns a stale answer into an open conflict instead of a failure', async () => {
    const save = vi.fn().mockRejectedValueOnce(stale()).mockResolvedValue({ saved: true })
    const inspect = vi
      .fn()
      .mockResolvedValue({ updatedAt: '2026-10-20T10:26:39Z', updatedBy: 'Ana' })
    const sc = useSaveConflict({ stamp: () => 'x', save, reload: () => {}, inspect })

    expect(await sc.run()).toBeUndefined()
    expect(sc.open.value).toBe(true)
    expect(sc.conflict.value).toEqual({ updatedAt: '2026-10-20T10:26:39Z', updatedBy: 'Ana' })
    expect(sc.busy.value).toBe(false)
  })

  it('opens the conflict even when the inspect lookup fails', async () => {
    const save = vi.fn().mockRejectedValue(stale())
    const sc = useSaveConflict({
      stamp: () => 'x',
      save,
      reload: () => {},
      inspect: () => Promise.reject(new Error('no')),
    })

    await sc.run()
    expect(sc.open.value).toBe(true)
    expect(sc.conflict.value).toEqual({})
  })

  it('rethrows anything that is not a stale answer', async () => {
    const other = new Error('validation failed')
    const sc = useSaveConflict({
      stamp: () => 'x',
      save: () => Promise.reject(other),
      reload: () => {},
    })

    await expect(sc.run()).rejects.toBe(other)
    expect(sc.open.value).toBe(false)
  })

  it('overwrite resaves without a stamp and closes the conflict', async () => {
    const save = vi.fn().mockRejectedValueOnce(stale()).mockResolvedValue({ mine: true })
    const sc = useSaveConflict({ stamp: () => '2026-01-01T00:00:00Z', save, reload: () => {} })

    await sc.run()
    expect(await sc.overwrite()).toEqual({ mine: true })
    expect(save).toHaveBeenLastCalledWith(undefined)
    expect(sc.open.value).toBe(false)
  })

  it('reload hands over to the screen and closes the conflict; keep editing only closes it', async () => {
    const reload = vi.fn().mockResolvedValue(undefined)
    const sc = useSaveConflict({ stamp: () => 'x', save: () => Promise.reject(stale()), reload })

    await sc.run()
    await sc.reload()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(sc.open.value).toBe(false)

    await sc.run()
    sc.keepEditing()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(sc.open.value).toBe(false)
  })

  it('recognises only the staleData type', () => {
    expect(isStaleError(stale())).toBe(true)
    expect(isStaleError(Object.assign(new Error('x'), { type: 'notFound' }))).toBe(false)
    expect(isStaleError(new Error('module was modified by someone else'))).toBe(false)
    expect(isStaleError(null)).toBe(false)
  })
})
