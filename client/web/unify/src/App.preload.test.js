import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

// The shell preloads no user list: avatars, names and mentions ask the user
// store for the people they show.

const source = readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'App.vue'), 'utf8')

describe('App shell preload', () => {
  it('does not load a list of users', () => {
    expect(source).not.toMatch(/useUserStore\s*\(/)
    expect(source).not.toMatch(/userList\s*\(/)
  })

  it('still preloads the namespace list', () => {
    expect(source).toMatch(/namespaceStore\.load\(\)/)
  })
})
