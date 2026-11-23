import { describe, expect, it, vi } from 'vitest'

// Messages as "key {named}", so a test reads which message and with what.
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k, named = {}) => [k.split('.').pop(), ...Object.values(named)].join(' '),
    locale: { value: 'en' },
  }),
}))
vi.mock('../stores/console', () => ({
  useConsoleStore: () => ({ currentUserID: '1', userById: id => ({ 7: { name: 'Ana' } })[id] }),
}))
vi.mock('../config/approvals', () => ({
  roleLines: () => [{ role: 'owner', state: 'awaiting', ids: ['7', '5'] }],
}))

const { useApprovalLines } = await import('./useApprovalLines')

describe('useApprovalLines', () => {
  it('names a holder the viewer cannot look up in words, never by ID', () => {
    const [line] = useApprovalLines(() => []).linesOf({})

    expect(line.text).toBe('awaiting AnaoranotherMember')
    expect(line.text).not.toContain('5')
  })
})
