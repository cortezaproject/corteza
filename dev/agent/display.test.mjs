// node --test dev/agent/display.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  DEFAULT_VIEWPORT,
  displayArgs,
  forceTheme,
  locale,
  size,
  theme,
  withTheme,
} from './display.mjs'

test('size defaults each side and accepts numeric strings', () => {
  assert.deepEqual(size(), DEFAULT_VIEWPORT)
  assert.deepEqual(size('700'), { width: 700, height: 900 })
  assert.deepEqual(size(390, 844), { width: 390, height: 844 })
})

test('size refuses what is not a sane pixel count', () => {
  for (const bad of ['wide', 0, -5, 12.5, 100, 9000]) assert.throws(() => size(bad), /width/)
  assert.throws(() => size(800, 'tall'), /height/)
})

test('theme takes light, dark or nothing', () => {
  assert.equal(theme(undefined), null)
  assert.equal(theme(''), null)
  assert.equal(theme('dark'), 'dark')
  assert.throws(() => theme('night'), /light, dark/)
})

test('displayArgs takes its flags out and leaves the rest in order', () => {
  const got = displayArgs(['--out', 'x', '--width', '700', '/a', '--theme', 'dark', '/b'])
  assert.deepEqual(got.viewport, { width: 700, height: 900 })
  assert.equal(got.theme, 'dark')
  assert.deepEqual(got.rest, ['--out', 'x', '/a', '/b'])
})

test('locale takes a language tag or nothing', () => {
  assert.equal(locale(undefined), null)
  assert.equal(locale(''), null)
  assert.equal(locale('ar'), 'ar')
  assert.equal(locale('sl-si'), 'sl-SI')
  assert.throws(() => locale('not a tag!'), /language tag/)
})

test('displayArgs takes --locale out', () => {
  const got = displayArgs(['/a', '--locale', 'ar'])
  assert.equal(got.locale, 'ar')
  assert.deepEqual(got.rest, ['/a'])
  assert.equal(displayArgs([]).locale, null)
})

test('withTheme overrides the theme and keeps every other field', () => {
  const body = JSON.stringify({ sub: '1', theme: 'light', access_token: 't' })
  assert.deepEqual(JSON.parse(withTheme(body, 'dark')), {
    sub: '1',
    theme: 'dark',
    access_token: 't',
  })
})

// A stand-in for a playwright page or context: records the route and replays
// a response through its handler.
function fakeTarget() {
  const target = { pattern: null, handler: null }
  target.route = async (pattern, handler) => {
    target.pattern = pattern
    target.handler = handler
  }
  target.serve = async (body, resourceType = 'xhr') => {
    let fulfilled = null
    await target.handler({
      request: () => ({ resourceType: () => resourceType }),
      continue: async () => (fulfilled = { continued: true }),
      fetch: async () => ({ text: async () => body }),
      fulfill: async opts => (fulfilled = opts),
    })
    return fulfilled.continued ? 'continued' : fulfilled.body
  }
  return target
}

test('forceTheme rewrites exactly the token and info responses', async () => {
  const t = fakeTarget()
  await forceTheme(t, 'dark')
  for (const url of [
    'http://localhost:1043/auth/oauth2/default-client',
    'http://localhost:1043/auth/oauth2/info',
    'http://localhost:1043/auth/oauth2/info?x=1',
  ])
    assert.match(url, t.pattern, url)
  for (const url of [
    'http://localhost:1043/auth/oauth2/authorize',
    'http://localhost:1043/api/system/users/oauth2/infoboard',
  ])
    assert.doesNotMatch(url, t.pattern, url)

  assert.equal(JSON.parse(await t.serve('{"theme":"light"}')).theme, 'dark')
  assert.equal(await t.serve('<html>error</html>'), '<html>error</html>')
  // the login redirect shares the token URL and must be left to the browser
  assert.equal(await t.serve('{"theme":"light"}', 'document'), 'continued')
})

test('forceTheme with no theme installs nothing', async () => {
  const t = fakeTarget()
  await forceTheme(t, null)
  assert.equal(t.pattern, null)
})
