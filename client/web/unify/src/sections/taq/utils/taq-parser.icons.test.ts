import { describe, it, expect } from 'vitest'
import { automationToVueFlow } from './taq-parser'

// A canvas node takes its icon from the catalog as it is now: an icon saved
// with the TAQ is the catalog's from its last save. A trigger is matched on
// its event and its resource, and a branch shows its gateway's icon.

const labels = { trigger: 'Trigger', step: 'Step', end: 'End', loop: 'Loop' }

const name = (value: string) => ({ type: 'name', value })

const catalog = {
  functions: [{ ref: 'composeRecordsCreate', groups: ['Records'], meta: { icon: name('plus') } }],
  triggers: [
    {
      eventType: 'afterCreate',
      resourceType: 'compose:record',
      groups: ['Records'],
      meta: { icon: name('plus') },
    },
    {
      eventType: 'afterCreate',
      resourceType: 'system:user',
      groups: ['Users'],
      meta: { icon: name('user-plus') },
    },
  ],
} as any

function parse(automation: any) {
  const state = automationToVueFlow(automation, labels, catalog)
  return (id: string) => state.nodes.find(n => n.id === id)?.data?.icon
}

describe('taq-parser icons', () => {
  it("prefers the catalog's icon to the one saved with the step", () => {
    const icon = parse({
      triggers: [{ triggerID: '1', handle: 'trigger_1', eventType: 'onManual' }],
      steps: [
        {
          stepID: '2',
          handle: 'step_2',
          kind: 'function',
          ref: 'composeRecordsCreate',
          meta: { icon: name('database') },
        },
        {
          stepID: '3',
          handle: 'step_3',
          kind: 'function',
          ref: 'gone',
          meta: { icon: name('bell') },
        },
      ],
      paths: [
        { parentID: '1', childID: '2' },
        { parentID: '2', childID: '3' },
      ],
    })
    expect(icon('step_2')).toEqual(name('plus'))
    // A step the catalog does not hold keeps the icon saved with it.
    expect(icon('step_3')).toEqual(name('bell'))
  })

  it("matches a trigger on its resource, so a user's event shows the user's icon", () => {
    const icon = parse({
      triggers: [
        {
          triggerID: '1',
          handle: 'trigger_1',
          eventType: 'afterCreate',
          resourceType: 'system:user',
          meta: { icon: name('users') },
        },
      ],
      steps: [],
      paths: [],
    })
    expect(icon('trigger_1')).toEqual(name('user-plus'))
  })

  it('shows each branch kind with its own icon', () => {
    const icon = parse({
      triggers: [{ triggerID: '1', handle: 'trigger_1', eventType: 'onManual' }],
      steps: [
        { stepID: '2', handle: 'step_2', kind: 'gateway', ref: 'gatewayExclusive' },
        { stepID: '3', handle: 'step_3', kind: 'gateway', ref: 'gatewayInclusive' },
      ],
      paths: [
        { parentID: '1', childID: '2' },
        { parentID: '1', childID: '3' },
      ],
    })
    expect(icon('step_2')).toEqual(name('directions-alt'))
    expect(icon('step_3')).toEqual(name('share-alt'))
  })
})
