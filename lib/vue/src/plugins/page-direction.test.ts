import { afterEach, describe, expect, it, vi } from 'vitest'

const system = vi.hoisted(() => ({ locale: 'en-US' }))

vi.mock('./primevue-locale', async importOriginal => ({
  ...(await importOriginal<typeof import('./primevue-locale')>()),
  systemLocale: () => system.locale,
}))

const { applyPageDirection, pageDirection, usePageDirection } = await import('./page-direction')

afterEach(() => {
  system.locale = 'en-US'
  document.documentElement.removeAttribute('dir')
})

describe('pageDirection', () => {
  it("follows the system locale's direction when nothing is set", () => {
    system.locale = 'ar-EG'
    expect(pageDirection()).toBe('rtl')
    expect(pageDirection('system')).toBe('rtl')
    system.locale = 'sl-SI'
    expect(pageDirection('')).toBe('ltr')
  })

  it('takes an explicit setting over the system locale', () => {
    system.locale = 'he'
    expect(pageDirection('ltr')).toBe('ltr')
    system.locale = 'en'
    expect(pageDirection('rtl')).toBe('rtl')
  })
})

describe('applyPageDirection', () => {
  it('writes the direction onto <html>, ltr included', () => {
    system.locale = 'fa'
    expect(applyPageDirection()).toBe('rtl')
    expect(document.documentElement.dir).toBe('rtl')

    applyPageDirection('ltr')
    expect(document.documentElement.dir).toBe('ltr')
  })

  it('tells usePageDirection what it applied', () => {
    const direction = usePageDirection()
    applyPageDirection('rtl')
    expect(direction.value).toBe('rtl')
    applyPageDirection('ltr')
    expect(direction.value).toBe('ltr')
  })
})
