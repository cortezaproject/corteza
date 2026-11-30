import { describe, expect, it } from 'vitest'
import { MESSAGING_ROUTES, reachableTabs } from './tabs'
import { fileKind, statusOf } from './rooms'

// TL;DR: Admin › Messaging shows Settings to whoever may read the settings,
// and Overview, Rooms and Files only to whoever may manage every room.
// Example: an administrator granted nothing new still sees Settings alone;
// granted "Manage every room" they see all four parts, Settings last.
describe('Admin › Messaging parts', () => {
  const holding =
    (...ops) =>
    (_resource, op) =>
      ops.includes(op)

  it('shows Settings alone to whoever may only read the settings', () => {
    expect(reachableTabs(holding('settings.read')).map(t => t.key)).toEqual(['settings'])
  })

  it('shows every part to whoever may also manage every room', () => {
    expect(
      reachableTabs(holding('settings.read', 'messaging-rooms.manage')).map(t => t.key),
    ).toEqual(['overview', 'rooms', 'files', 'settings'])
  })

  it('shows the rooms without the settings to whoever may only manage them', () => {
    expect(reachableTabs(holding('messaging-rooms.manage')).map(t => t.key)).toEqual([
      'overview',
      'rooms',
      'files',
    ])
  })

  it('shows nothing to whoever holds neither', () => {
    expect(reachableTabs(holding())).toEqual([])
  })

  it('counts the bare address among its routes, for the drawer', () => {
    expect(MESSAGING_ROUTES).toContain('system.messaging')
    expect(MESSAGING_ROUTES).toContain('system.messaging.settings')
  })
})

// TL;DR: a row's one state: deleted first, then no owner, then quiet after 90
// days without a message, else active.
// Example: a room nobody wrote in since March but whose owner left reads "No
// owner", not "Quiet".
describe('a conversation state', () => {
  const now = Date.parse('2026-11-30T12:00:00Z')
  const old = '2026-03-01T00:00:00Z'
  const recent = '2026-11-29T00:00:00Z'

  it('reads deleted before anything else', () => {
    expect(statusOf({ deletedAt: recent, owned: false, lastMessageAt: old }, now)).toBe('deleted')
  })
  it('reads no owner before quiet', () => {
    expect(statusOf({ owned: false, lastMessageAt: old }, now)).toBe('noOwner')
  })
  it('reads quiet after 90 days without a message, counting from creation if none', () => {
    expect(statusOf({ owned: true, lastMessageAt: old }, now)).toBe('quiet')
    expect(statusOf({ owned: true, createdAt: old }, now)).toBe('quiet')
  })
  it('reads active otherwise', () => {
    expect(statusOf({ owned: true, lastMessageAt: recent }, now)).toBe('active')
  })
})

// TL;DR: a file shows managers its kind in words, from its type and media
// type, never from its name.
// Example: an XLSX file is a spreadsheet, a PNG an image, a file with no
// type a plain file.
describe('a file kind', () => {
  it('reads the common types', () => {
    expect(fileKind('XLSX')).toBe('spreadsheet')
    expect(fileKind('pdf')).toBe('pdf')
    expect(fileKind('ZIP', 'application/zip')).toBe('archive')
    expect(fileKind('DOCX')).toBe('document')
  })
  it('falls back on the media type', () => {
    expect(fileKind('PNG', 'image/png')).toBe('image')
    expect(fileKind('', 'image/heic')).toBe('anyImage')
    expect(fileKind('MOV', 'video/quicktime')).toBe('video')
    expect(fileKind('', 'application/octet-stream')).toBe('other')
  })
})
