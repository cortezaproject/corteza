import { describe, expect, it } from 'vitest'
import { keyFromPath, refusal, translate } from './shell'

describe('public shell', () => {
  it('reads the key from the link, under any base', () => {
    expect(keyFromPath('/p/AN6dtl_-x9')).toBe('AN6dtl_-x9')
    expect(keyFromPath('/human/p/abc/')).toBe('abc')
    expect(keyFromPath('/p/')).toBe('')
    expect(keyFromPath('/p/a/b')).toBe('')
    expect(keyFromPath('/p/..%2f')).toBe('')
  })

  it('fills the locale string and falls back to its path', () => {
    const bundle = { app: { public: { poweredBy: 'Powered by @Human · goes to {name}' } } }
    expect(translate(bundle, 'app.public.poweredBy', { name: 'Survey' })).toBe(
      'Powered by @Human · goes to Survey',
    )
    expect(translate(bundle, 'app.public.missing')).toBe('app.public.missing')
    expect(translate(bundle, 'app.public.poweredBy')).toBe('Powered by @Human · goes to {name}')
  })

  it('words a refused call by what the bridge answered', () => {
    const t = path => path
    expect(refusal(429, {}, t)).toBe('app.public.tooMany')
    expect(refusal(404, { error: 'this app is not available' }, t)).toBe('app.public.unavailable')
    expect(refusal(200, { error: 'module "x" is not declared for this app' }, t)).toBe(
      'module "x" is not declared for this app',
    )
    expect(refusal(500, {}, t)).toBe('HTTP 500')
  })
})
