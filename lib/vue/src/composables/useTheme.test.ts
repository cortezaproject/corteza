import { describe, expect, it } from 'vitest'
import { getTheme } from './useTheme'
import { TOOLTIP_MAX_WIDTH } from '../directives/tooltip'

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

  it('caps every tooltip at the shared width and spaces its lines', () => {
    const preset: any = getTheme('light')
    expect(preset.components.tooltip.root.maxWidth).toBe(TOOLTIP_MAX_WIDTH)
    expect(preset.css({ dt: () => '' })).toMatch(/\.p-tooltip-text\s*\{[^}]*line-height:\s*1\.4/)
  })
})
