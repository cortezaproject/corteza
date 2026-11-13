// node --test dev/agent/pagebuild.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))

test('a block keeps the description its spec gives it', () => {
  const out = execFileSync(
    'python3',
    [
      '-c',
      'import json, pagebuild; print(json.dumps(pagebuild.build_blocks([{"kind": "Content", "xywh": [0, 0, 6, 4], "description": "What this shows"}], {}, {})))',
    ],
    { cwd: here, encoding: 'utf8' },
  )
  assert.equal(JSON.parse(out)[0].description, 'What this shows')
})
