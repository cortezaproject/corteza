import { describe, it, expect } from 'vitest'
import { currentTheme, useIsDark } from './useTheme'

describe('useIsDark', () => {
  it('follows the theme the preset was last built for', () => {
    const isDark = useIsDark()
    currentTheme.value = 'dark'
    expect(isDark.value).toBe(true)
    currentTheme.value = 'light'
    expect(isDark.value).toBe(false)
  })
})
