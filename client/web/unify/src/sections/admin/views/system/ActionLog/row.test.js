import { describe, expect, it } from 'vitest'
import { describedName, detailOf, shortRef, subjectOf, telling } from './row'

const ev = (resource, action, description) => ({ resource, action, description })

describe('subjectOf', () => {
  it('prefers the name read for the resource', () => {
    const e = ev('corteza::compose:module/1/2', 'create', 'created Ticket')
    expect(subjectOf(e, 'Tickets')).toBe('Tickets')
  })

  it('takes the name a deleted resource left in its description', () => {
    const e = ev('corteza::compose:module/1/2', 'create', 'created Ticket')
    expect(subjectOf(e)).toBe('Ticket')
    expect(subjectOf(ev('corteza::system:project/9', 'delete', 'deleted e2e_x'))).toBe('e2e_x')
  })

  it('falls back to the kind and the end of the ID', () => {
    const e = ev(
      'corteza::compose:record/1/2/521343520630112257',
      'create',
      'created 521343520630112257',
    )
    expect(subjectOf(e)).toBe('Record …2257')
  })

  it('names nothing for an event about no resource in particular', () => {
    expect(
      subjectOf(ev('corteza::system:auth', 'authenticate', 'successfully authenticated')),
    ).toBe('')
    expect(subjectOf(ev('corteza::system:user/*', 'search', 'searched for users'))).toBe('')
  })
})

describe('describedName', () => {
  it('reads only descriptions of actions that name their resource', () => {
    const e = ev('corteza::system:user-group/4', 'members', 'searched for members of user group 4')
    expect(describedName(e)).toBe('')
  })

  it('never reads a failure as a name', () => {
    const e = ev('corteza::system:project/9', 'update', 'failed: updated e2e_x')
    expect(describedName(e)).toBe('')
  })
})

describe('shortRef', () => {
  it('needs a real ID', () => {
    expect(shortRef(ev('corteza::compose:module/1/0', 'create', ''))).toBe('')
    expect(shortRef(ev('corteza::system:auth', 'authenticate', ''))).toBe('')
  })
})

describe('detailOf', () => {
  it('drops a description that only restates the subject', () => {
    expect(detailOf(ev('corteza::system:project/9', 'delete', 'deleted e2e_x'), 'e2e_x')).toBe('')
  })

  it('keeps one that says more', () => {
    const e = ev('corteza::system:auth', 'authenticate', 'successfully authenticated with password')
    expect(detailOf(e, '')).toBe('successfully authenticated with password')
    expect(detailOf(ev('corteza::system:user/5', 'update', 'updated agent_dev'), 'Dev Agent')).toBe(
      'updated agent_dev',
    )
  })

  it('keeps a failure reason without the subject at its end', () => {
    const e = ev(
      'corteza::system:project/9',
      'raiseGateRequest',
      'failed: requested gate sign-off on e2e_x',
    )
    expect(detailOf(e, 'e2e_x')).toBe('failed: requested gate sign-off')
    expect(detailOf(e, 'other')).toBe('failed: requested gate sign-off on e2e_x')
  })

  it('leaves off the ID of a subject it already names', () => {
    const e = ev(
      'corteza::system:user-group/491878955064819713',
      'members',
      'searched for members of user group 491878955064819713',
    )
    expect(detailOf(e, 'TEst')).toBe('searched for members of user group')
    expect(detailOf(e, '')).toBe('searched for members of user group 491878955064819713')
  })

  it('hides a description that is only a verb and an ID', () => {
    expect(telling('created 521343520630112257')).toBe(false)
    expect(detailOf(ev('corteza::compose:record/1/2/3', 'create', 'created 3'), 'Record …3')).toBe(
      '',
    )
  })
})
