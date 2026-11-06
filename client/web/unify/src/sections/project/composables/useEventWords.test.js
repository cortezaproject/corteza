import { describe, expect, it, vi } from 'vitest'

// Messages as "key {named}", so a test reads which message and with what.
const KNOWN = [
  'project.console.changeLog.keys.meta_color',
  'project.console.changeLog.roleMember.memberAdd',
  'project.console.changeLog.member.addMember',
  'project.console.eventLog.done.create',
  'project.console.eventLog.types.system.project-policy',
  'project.console.eventLog.object',
]
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k, named = {}) => [k.split('.').pop(), ...Object.values(named)].join(' '),
    te: k => KNOWN.includes(k),
  }),
}))
vi.mock('../stores/console', () => ({
  useConsoleStore: () => ({ userById: id => ({ 7: { name: 'Ana' }, 9: { name: 'Bo' } })[id] }),
}))
vi.mock('./useRoleText', () => ({
  useRoleText: () => ({ stageName: s => s, sectionName: s => s, roleName: r => `role:${r}` }),
}))

const { useEventWords } = await import('./useEventWords')

const project = 'corteza::system:project/1'

describe('useEventWords', () => {
  const { words, keyLabel, who, areaLabel } = useEventWords()

  it('names the person and roles of a membership change', () => {
    const added = words({
      resource: project,
      action: 'addMember',
      delta: [
        { key: 'member', new: ['9'] },
        { key: 'role', new: ['builder'] },
      ],
    })
    expect(added).toEqual({ object: 'addMember Bo role:builder', done: '' })

    const role = words({
      resource: 'corteza::system:role/3',
      action: 'memberAdd',
      delta: [
        { key: 'member', new: ['9'] },
        { key: 'roleName', new: ['Agents'] },
      ],
    })
    expect(role.object).toBe('memberAdd Bo Agents')
  })

  it('reads a known kind and verb, the thing first', () => {
    expect(
      words({
        resource: 'corteza::system:project-policy/2',
        action: 'create',
        description: 'created Acceptable use',
      }),
    ).toEqual({ object: 'Object project-policy Acceptable use', done: 'create' })
  })

  it('words a changed key the console names, and keeps others as recorded', () => {
    expect(keyLabel('meta.color')).toBe('meta_color')
    expect(keyLabel('meta.weird')).toBe('meta.weird')
  })

  it('says who and where', () => {
    expect(who({ actorID: '7' })).toBe('Ana')
    expect(who({ actorID: '0' })).toBe('system')
    expect(areaLabel({ area: 'comply.euAiAct' })).toBe('comply › euAiAct')
    expect(areaLabel({ area: '' })).toBe('noArea')
  })
})
