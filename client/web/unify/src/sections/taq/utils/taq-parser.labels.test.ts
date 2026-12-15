import { describe, it, expect } from 'vitest'
import { automationToVueFlow, conditionToSegments, conditionToShort } from './taq-parser'

// The canvas words for unnamed nodes and condition operators are the caller's,
// so they arrive translated.

const labels = { trigger: 'Auslöser', step: 'Schritt', end: 'Ende', loop: 'Schleife' }

const ops = { eq: 'ist', and: 'UND', isNull: 'ist leer' }

describe('taq-parser labels', () => {
  it('names unnamed triggers, steps, ends and loops with the given words', () => {
    const state = automationToVueFlow(
      {
        triggers: [{ triggerID: '1', handle: 'trigger_1' }],
        steps: [
          { stepID: '2', handle: 'step_2', kind: 'function', ref: '' },
          { stepID: '3', handle: 'step_3', kind: 'iterator', ref: 'each' },
        ],
        paths: [
          { parentID: '1', childID: '2' },
          { parentID: '2', childID: '3' },
        ],
      } as any,
      labels,
    )
    const label = (id: string) => state.nodes.find(n => n.id === id)?.data?.label
    expect(label('trigger_1')).toBe('Auslöser')
    expect(label('step_2')).toBe('Schritt')
    // The iterator's open body and its exit.
    expect(label('loop_step_3_0')).toBe('Schleife')
    expect(label('end_step_3_1')).toBe('Ende')
  })

  it('names a termination step with the given word', () => {
    const state = automationToVueFlow(
      {
        triggers: [{ triggerID: '1', handle: 'trigger_1', eventType: 'onManual' }],
        steps: [{ stepID: '2', handle: 'step_2', kind: 'termination', ref: 'termination' }],
        paths: [{ parentID: '1', childID: '2' }],
      } as any,
      labels,
    )
    expect(state.nodes.find(n => n.id === 'step_2')?.data?.label).toBe('Ende')
  })

  it('writes condition summaries with the given operator words', () => {
    const condition = {
      ref: 'and',
      args: [
        { ref: 'eq', args: [{ symbol: 'a' }, { value: { '@value': '1' } }] },
        { ref: 'isNull', args: [{ symbol: 'b' }] },
      ],
    }
    expect(conditionToShort(condition, ops)).toBe('a ist 1 UND b ist leer')
    expect(
      conditionToSegments(condition, ops)
        .map(s => s.value)
        .join(''),
    ).toBe('a ist 1 UND b ist leer')
  })
})

describe('taq-parser — is one of', () => {
  it('writes a list value as its items joined by commas', () => {
    const condition = {
      ref: 'in',
      args: [
        { symbol: 'notes', meta: { scope: 'trigger_1' } },
        {
          value: {
            '@type': 'Array',
            '@value': [
              { '@type': 'String', '@value': 'urgent' },
              { '@type': 'String', '@value': 'rush' },
            ],
          },
        },
      ],
    }
    const ops = { in: 'is one of' }
    expect(conditionToShort(condition, ops)).toBe('notes is one of urgent, rush')
    expect(conditionToSegments(condition, ops).at(-1)).toEqual({
      type: 'text',
      value: 'urgent, rush',
    })
  })
})
