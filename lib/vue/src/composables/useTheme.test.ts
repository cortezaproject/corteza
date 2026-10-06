import { describe, expect, it } from 'vitest'
import { getTheme } from './useTheme'

const SEVERITIES = ['info', 'success', 'warn', 'error'] as const

describe('the theme preset', () => {
  for (const mode of ['light', 'dark'] as const) {
    it(`writes ${mode} message text in the ordinary text colour, every severity`, () => {
      const preset: any = getTheme(mode)
      const scheme = preset.components.message.colorScheme[mode]
      for (const severity of SEVERITIES) expect(scheme[severity].color).toBe('{text.color}')
    })
  }

  it('keeps each message icon in its own colour, in both modes', () => {
    const css: string = (getTheme('light') as any).css({ dt: () => '' })
    for (const severity of SEVERITIES) {
      expect(css).toContain(`.p-message-${severity}:not(.p-message-simple) .p-message-icon`)
      expect(css).toContain(`.dark .p-message-${severity}:not(.p-message-simple) .p-message-icon`)
    }
  })
})
