import { describe, it, expect } from 'vitest'
import { appIconFallback, resolveAppLogoUrl } from './appIcons'

const iconMap = {
  'applications/default-app.png': '/assets/default-app.png',
  'applications/namespaces.png': '/assets/namespaces.png',
}
const base = 'http://localhost:1743/api/system'
const app = (logo: string) => ({ unify: { logo } })

describe('resolveAppLogoUrl', () => {
  it('gives a bundled icon from the map', () => {
    expect(resolveAppLogoUrl(app('applications/namespaces.png'), base, iconMap)).toBe(
      '/assets/namespaces.png',
    )
  })

  it('gives the default icon for a built-in path the map does not hold', () => {
    for (const logo of [
      'applications/low-code-platform.png',
      'applications/reporter.png',
      'applications/privacy.png',
      'applications/video-conference.png',
    ]) {
      expect(resolveAppLogoUrl(app(logo), base, iconMap), logo).toBe('/assets/default-app.png')
    }
  })

  it('gives the default icon when there is no logo', () => {
    expect(resolveAppLogoUrl(app(''), base, iconMap)).toBe('/assets/default-app.png')
  })

  it('keeps an uploaded or external logo', () => {
    expect(
      resolveAppLogoUrl(
        app('http://localhost:1743/api/system/attachment/1/logo.png'),
        base,
        iconMap,
      ),
    ).toBe('http://localhost:1743/api/system/attachment/1/logo.png')
    expect(resolveAppLogoUrl(app('https://cdn.example.com/a.png'), base, iconMap)).toBe(
      'https://cdn.example.com/a.png',
    )
  })
})

describe('appIconFallback', () => {
  it('swaps a broken image for the default icon, once', () => {
    const img = document.createElement('img')
    img.src = 'https://cdn.example.com/gone.png'
    const onError = appIconFallback(iconMap)

    onError({ target: img } as unknown as Event)
    expect(img.getAttribute('src')).toBe('/assets/default-app.png')

    img.src = 'https://cdn.example.com/other.png'
    onError({ target: img } as unknown as Event)
    expect(img.getAttribute('src')).toBe('https://cdn.example.com/other.png')
  })

  it('leaves the image alone when the host has no default icon', () => {
    const img = document.createElement('img')
    img.src = 'https://cdn.example.com/gone.png'
    appIconFallback({})({ target: img } as unknown as Event)
    expect(img.getAttribute('src')).toBe('https://cdn.example.com/gone.png')
  })
})
