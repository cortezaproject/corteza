import { describe, expect, it } from 'vitest'
import {
  authMethods,
  checkProblems,
  connectionState,
  connectorParams,
  defaultAuthMethod,
  fieldKind,
  initialParams,
  newConnectionName,
  paramsToSave,
  savedSecret,
} from './connectionSetup'

const OAUTH = 'oauth2_authorization_code'

const gmail = {
  service: { authOptions: [{ method: 'service_account' }, { method: OAUTH, oauthApp: 'google' }] },
  derivedParams: [
    { name: 'key', scope: 'auth', type: 'secret' },
    { name: 'key', scope: 'auth', type: 'secret' },
    { name: 'limit', scope: 'query', type: 'number', default: '10' },
    { name: 'region', options: ['eu', 'us'] },
  ],
}

describe('connectionSetup', () => {
  it('picks an input for each parameter', () => {
    expect(fieldKind({ name: 'region', options: ['eu'] })).toBe('select')
    expect(fieldKind({ name: 'x', type: 'secret' })).toBe('password')
    expect(fieldKind({ name: 'apiKey' })).toBe('password')
    expect(fieldKind({ name: 'body', type: 'json' })).toBe('textarea')
    expect(fieldKind({ name: 'limit', type: 'integer' })).toBe('number')
    expect(fieldKind({ name: 'serviceAccountJSON', type: 'string' })).toBe('textarea')
    expect(fieldKind({ name: 'host' })).toBe('text')
  })

  it('lists each parameter once', () => {
    expect(connectorParams(gmail).map(p => p.name)).toEqual(['key', 'limit', 'region'])
  })

  it('offers signing in with the provider first', () => {
    expect(authMethods(gmail).map(m => m.method)).toEqual([OAUTH, 'service_account'])
  })

  it('starts on the saved way of signing in, else the provider sign-in when it works', () => {
    expect(defaultAuthMethod(gmail, { config: { authMethod: 'service_account' } })).toBe(
      'service_account',
    )
    expect(defaultAuthMethod(gmail, null)).toBe(OAUTH)
    expect(defaultAuthMethod(gmail, null, { oauthReady: false })).toBe('service_account')
    expect(defaultAuthMethod({ service: { auth: { method: 'apikey' } } }, null)).toBe('apikey')
  })

  it('fills the form from saved values, else defaults, and saves only what is filled in', () => {
    const values = initialParams(gmail, [{ name: 'key', value: 's3cret' }])
    expect(values).toEqual({ key: 's3cret', limit: 10, region: '' })
    expect(paramsToSave(gmail, values)).toEqual([
      { scope: 'auth', name: 'key', value: 's3cret' },
      { scope: 'query', name: 'limit', value: '10' },
    ])
  })

  it('knows which parameters hold a saved credential', () => {
    expect(savedSecret({ maskedParams: ['key'] }, 'key')).toBe(true)
    expect(savedSecret({ maskedParams: ['key'] }, 'limit')).toBe(false)
    expect(savedSecret(null, 'key')).toBe(false)
  })

  it('tells where a connection stands', () => {
    expect(connectionState({ status: 'active' })).toBe('connected')
    expect(connectionState({ status: 'draft', config: { authMethod: OAUTH } })).toBe('signIn')
    expect(
      connectionState({ status: 'draft', config: { authMethod: OAUTH, credentialID: '7' } }),
    ).toBe('unfinished')
    expect(connectionState({ status: 'draft', config: { authMethod: 'apikey' } })).toBe(
      'unfinished',
    )
  })

  it('names what a check found wrong', () => {
    expect(checkProblems({ connectivity: { ok: true }, auth: { ok: true } })).toEqual([])
    expect(
      checkProblems({
        connectivity: { ok: true },
        auth: { ok: false, message: 'bad key' },
        probe: { ok: false, message: '404' },
      }),
    ).toEqual([
      ['auth', 'bad key'],
      ['probe', '404'],
    ])
  })

  it('names a reason once when several parts failed for it', () => {
    expect(
      checkProblems({
        connectivity: { ok: false, message: 'bad PEM' },
        auth: { ok: false, message: 'network error: bad PEM' },
      }),
    ).toEqual([['connectivity', 'bad PEM']])
  })

  it('numbers a new connection after the first', () => {
    expect(newConnectionName('Gmail')).toBe('Gmail')
    expect(newConnectionName('Gmail', [{ name: 'Gmail' }, { name: 'Gmail 2' }])).toBe('Gmail 3')
  })
})
