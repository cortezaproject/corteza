import { describe, it, expect } from 'vitest'
import { missingProviderFields, providerNotConfigured } from './providerReady'

describe('missingProviderFields', () => {
  it('needs a key and a secret for a standard provider', () => {
    expect(missingProviderFields({ handle: 'google', enabled: true })).toEqual(['key', 'secret'])
    expect(missingProviderFields({ key: 'id', secret: ' ' })).toEqual(['secret'])
    expect(missingProviderFields({ key: 'id', secret: 's' })).toEqual([])
  })

  it('also needs a handle and an issuer for an OIDC provider', () => {
    const oidc = { oidc: true }
    expect(missingProviderFields({ key: 'id', secret: 's' }, oidc)).toEqual(['handle', 'issuer'])
    expect(
      missingProviderFields({ handle: 'okta', issuer: 'https://x', key: 'id', secret: 's' }, oidc),
    ).toEqual([])
  })
})

describe('providerNotConfigured', () => {
  it('flags only an enabled provider that lacks a field', () => {
    expect(providerNotConfigured({ enabled: true, key: '', secret: '' })).toBe(true)
    expect(providerNotConfigured({ enabled: false, key: '', secret: '' })).toBe(false)
    expect(providerNotConfigured({ enabled: true, key: 'id', secret: 's' })).toBe(false)
    expect(providerNotConfigured({ enabled: true, key: 'id', secret: 's' }, { oidc: true })).toBe(
      true,
    )
  })
})
