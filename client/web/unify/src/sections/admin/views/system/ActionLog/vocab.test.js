import { describe, expect, it } from 'vitest'
import { resourceLabel, resourceTypeLabel } from './vocab'

describe('resource labels', () => {
  it('names a listed kind in words, with or without the key prefix', () => {
    expect(resourceTypeLabel('corteza::compose:record/1/2/3')).toBe('Record')
    expect(resourceTypeLabel('compose:record/1/2/3')).toBe('Record')
    expect(resourceLabel('corteza::system:user/7')).toBe('User (7)')
  })

  it('shows an unlisted kind by its key without the prefix', () => {
    expect(resourceTypeLabel('corteza::system:project-policy/1/2')).toBe('system:project-policy')
    expect(resourceLabel('corteza::system:project-policy/1/2')).toBe('system:project-policy/1/2')
    expect(resourceTypeLabel('system:chat-room')).toBe('system:chat-room')
  })
})
