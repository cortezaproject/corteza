// node --test dev/agent/drive.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { checkEntry } from './drive.mjs'

test('a check records its condition', () => {
  assert.deepEqual(checkEntry('saves', true), { name: 'saves', ok: true, detail: '' })
  assert.deepEqual(checkEntry('saves', 0, 'at /'), { name: 'saves', ok: false, detail: 'at /' })
})

test('a condition passed in place of the name fails', () => {
  const e = checkEntry(1 === 2, 'saves')
  assert.equal(e.ok, false)
  assert.match(e.detail, /name must come first/)
})
