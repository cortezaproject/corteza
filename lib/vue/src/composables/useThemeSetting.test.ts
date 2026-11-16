import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick, ref } from 'vue'

const os = vi.hoisted(() => ({ scheme: null as any }))

vi.mock('./useBrandLogo', () => ({ useOsColorScheme: () => os.scheme }))
vi.mock('./useTheme', () => ({ useTheme: vi.fn() }))

const { followTheme, resolveTheme } = await import('./useThemeSetting')

os.scheme = ref('light')

afterEach(() => {
  os.scheme.value = 'light'
})

describe('resolveTheme', () => {
  it('keeps an explicit light or dark', () => {
    os.scheme.value = 'dark'
    expect(resolveTheme('light')).toBe('light')
    os.scheme.value = 'light'
    expect(resolveTheme('dark')).toBe('dark')
  })

  it("takes the system's colour scheme when nothing is set", () => {
    os.scheme.value = 'dark'
    expect(resolveTheme('')).toBe('dark')
    expect(resolveTheme(undefined)).toBe('dark')
    expect(resolveTheme('system')).toBe('dark')
  })
})

describe('followTheme', () => {
  it("redraws as the system's colour scheme changes while set to the system's", async () => {
    const apply = vi.fn()
    followTheme('', apply)
    expect(apply).toHaveBeenLastCalledWith('light')

    os.scheme.value = 'dark'
    await nextTick()
    expect(apply).toHaveBeenLastCalledWith('dark')
  })

  it('stays put on an explicit theme, and stops following the last setting', async () => {
    const first = vi.fn()
    followTheme('', first)
    const second = vi.fn()
    followTheme('light', second)
    expect(second).toHaveBeenCalledWith('light')

    os.scheme.value = 'dark'
    await nextTick()
    expect(first).toHaveBeenCalledTimes(1)
    expect(second).toHaveBeenCalledTimes(1)
  })
})
