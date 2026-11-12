import { describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { useEditConflict } from './useEditConflict'

const stale = Object.assign(new Error('stale'), { type: 'staleData' })

const make = (item, write) => {
  const reload = vi.fn().mockResolvedValue()
  const onError = vi.fn()
  return { reload, onError, edit: useEditConflict({ item: ref(item), write, reload, onError }) }
}

describe('useEditConflict', () => {
  it('writes the form with the stamp the item was loaded with', async () => {
    const write = vi.fn().mockResolvedValue({})
    const { edit } = make({ updatedAt: '2026-11-12T10:00:00.000Z' }, write)
    expect(await edit.save({ name: 'Mine' })).toBe(true)
    expect(write).toHaveBeenCalledWith({ name: 'Mine' }, '2026-11-12T10:00:00.000Z')
    expect(edit.open.value).toBe(false)
  })

  it('stamps an item never updated with when it was made', async () => {
    const write = vi.fn().mockResolvedValue({})
    const { edit } = make({ updatedAt: null, createdAt: '2026-11-01T09:00:00.000Z' }, write)
    await edit.save({})
    expect(write).toHaveBeenCalledWith({}, '2026-11-01T09:00:00.000Z')
  })

  it('opens the conflict on a stale answer, and Overwrite writes the form unstamped', async () => {
    const write = vi.fn().mockRejectedValueOnce(stale).mockResolvedValue({})
    const { edit } = make({ updatedAt: '2026-11-12T10:00:00.000Z' }, write)
    expect(await edit.save({ name: 'Mine' })).toBe(false)
    expect(edit.open.value).toBe(true)
    expect(await edit.overwrite()).toBe(true)
    expect(write).toHaveBeenLastCalledWith({ name: 'Mine' }, undefined)
    expect(edit.open.value).toBe(false)
  })

  it('reloads the stored item and says when, closing the conflict', async () => {
    const write = vi.fn().mockRejectedValue(stale)
    const { edit, reload } = make({ updatedAt: '2026-11-12T10:00:00.000Z' }, write)
    await edit.save({})
    await edit.reload()
    expect(reload).toHaveBeenCalled()
    expect(edit.reloadedAt.value).toBeInstanceOf(Date)
    expect(edit.open.value).toBe(false)
  })

  it('throws any other failure from save, and hands overwrite and reload failures to onError', async () => {
    const boom = new Error('boom')
    const write = vi
      .fn()
      .mockRejectedValueOnce(boom)
      .mockRejectedValueOnce(stale)
      .mockRejectedValue(boom)
    const { edit, reload, onError } = make({ updatedAt: '2026-11-12T10:00:00.000Z' }, write)
    await expect(edit.save({})).rejects.toBe(boom)
    await edit.save({})
    expect(await edit.overwrite()).toBe(false)
    expect(onError).toHaveBeenCalledWith(boom)
    reload.mockRejectedValueOnce(boom)
    await edit.reload()
    expect(onError).toHaveBeenCalledTimes(2)
  })
})
