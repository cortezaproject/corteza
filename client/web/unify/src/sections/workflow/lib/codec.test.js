import { describe, it, expect } from 'vitest'
import { decodeWorkflow, encodeWorkflow } from './codec'
import { STEP_NODE, VISUAL_NODE } from './style'

// ─── Minimal factories ────────────────────────────────────────────────────────

function makeStep(overrides = {}) {
  return {
    stepID: '10',
    kind: 'function',
    ref: 'some-fn',
    arguments: [],
    results: [],
    meta: {
      label: 'My step',
      description: 'desc',
      visual: {
        id: '10',
        value: 'My step',
        xywh: [100, 200, 200, 80],
        parent: '1',
      },
    },
    ...overrides,
  }
}

function makeTrigger(overrides = {}) {
  return {
    triggerID: 'T1',
    workflowID: 'W1',
    resourceType: 'compose:record',
    eventType: 'afterCreate',
    enabled: true,
    constraints: [],
    stepID: '10',
    meta: {
      name: 'On create',
      description: 'trigger desc',
      visual: {
        id: 'TR1',
        value: 'On create',
        xywh: [0, 0, 200, 80],
        parent: '1',
        edges: [],
      },
    },
    ...overrides,
  }
}

function makeWorkflow(steps = [], paths = []) {
  return { steps, paths }
}

// ─── Handle ↔ mxGraph coord round-trip ───────────────────────────────────────

describe('handle ↔ mxGraph round-trip', () => {
  const HANDLE_PAIRS = [
    ['source-bottom', 'target-top'],
    ['source-bottom-left', 'target-top-right'],
    ['source-bottom-right', 'target-top-left'],
    ['source-right', 'target-left'],
    ['source-left', 'target-right'],
    ['source-top', 'target-bottom'],
  ]

  it.each(HANDLE_PAIRS)('%s → %s survives encode→decode', (src, tgt) => {
    const step = makeStep()
    const termination = makeStep({
      stepID: '20',
      kind: 'termination',
      meta: { label: 'End', visual: { id: '20', xywh: [300, 200, 200, 80], parent: '1' } },
    })
    const path = {
      parentID: '10',
      childID: '20',
      expr: '',
      meta: {
        visual: {
          id: 'E1',
          style: '', // will be populated by encode
          points: [],
          parent: '1',
        },
      },
    }

    const workflow = makeWorkflow([step, termination], [path])
    const { nodes, edges } = decodeWorkflow(workflow, [])

    // Manually set handles to simulate what VueFlow does after a user drags
    const edge = edges.find(e => e.source === '10' && e.target === '20')
    expect(edge).toBeDefined()
    edge.sourceHandle = src
    edge.targetHandle = tgt

    // Encode back
    const { paths } = encodeWorkflow(nodes, edges)
    expect(paths).toHaveLength(1)
    const encodedStyle = paths[0].meta.visual.style

    // Decode the encoded style
    const workflow2 = makeWorkflow(
      [step, termination],
      [{ ...path, meta: { visual: { id: 'E1', style: encodedStyle, points: [], parent: '1' } } }],
    )
    const { edges: edges2 } = decodeWorkflow(workflow2, [])
    const edge2 = edges2.find(e => e.source === '10' && e.target === '20')
    expect(edge2).toBeDefined()
    expect(edge2.sourceHandle).toBe(src)
    expect(edge2.targetHandle).toBe(tgt)
  })
})

// ─── decodeWorkflow ───────────────────────────────────────────────────────────

describe('decodeWorkflow', () => {
  it('converts steps to nodes', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes } = decodeWorkflow(wf, [])
    expect(nodes).toHaveLength(1)
    const n = nodes[0]
    expect(n.id).toBe('10')
    expect(n.type).toBe('workflow')
    expect(n.data.kind).toBe('function')
    expect(n.data.ref).toBe('some-fn')
    expect(n.data.label).toBe('My step')
    expect(n.position).toEqual({ x: 100, y: 200 })
  })

  it('termination step → termination node type', () => {
    const { nodes } = decodeWorkflow(makeWorkflow([makeStep({ kind: 'termination' })]), [])
    expect(nodes[0].type).toBe('termination')
  })

  it('visual step → visual node type with zIndex -1', () => {
    const step = makeStep({ kind: 'visual' })
    step.meta.visual.xywh = [0, 0, 400, 240]
    const { nodes } = decodeWorkflow(makeWorkflow([step]), [])
    expect(nodes[0].type).toBe('visual')
    expect(nodes[0].zIndex).toBe(-1)
  })

  it('upgrades legacy "workflow" kind to "exec-workflow"', () => {
    const { nodes } = decodeWorkflow(makeWorkflow([makeStep({ kind: 'workflow' })]), [])
    expect(nodes[0].data.kind).toBe('exec-workflow')
  })

  it('converts paths to edges', () => {
    const step1 = makeStep({
      stepID: '1',
      meta: { visual: { id: '1', xywh: [0, 0, 200, 80], parent: '1' } },
    })
    const step2 = makeStep({
      stepID: '2',
      meta: { visual: { id: '2', xywh: [300, 0, 200, 80], parent: '1' } },
    })
    const path = {
      parentID: '1',
      childID: '2',
      expr: 'x > 0',
      meta: {
        label: 'yes',
        visual: {
          id: 'P1',
          value: 'yes',
          style: 'exitX=0.5;exitY=1;exitDx=0;exitDy=0;entryX=0.5;entryY=0;entryDx=0;entryDy=0;',
          points: [],
          parent: '1',
        },
      },
    }
    const { edges } = decodeWorkflow(makeWorkflow([step1, step2], [path]), [])
    expect(edges).toHaveLength(1)
    const e = edges[0]
    expect(e.source).toBe('1')
    expect(e.target).toBe('2')
    expect(e.data.expr).toBe('x > 0')
    expect(e.sourceHandle).toBe('source-bottom')
    expect(e.targetHandle).toBe('target-top')
  })

  it('converts triggers to trigger nodes', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes } = decodeWorkflow(wf, [makeTrigger()])
    const triggerNode = nodes.find(n => n.type === 'trigger')
    expect(triggerNode).toBeDefined()
    expect(triggerNode.data.kind).toBe('trigger')
    expect(triggerNode.data.label).toBe('On create')
    expect(triggerNode.data.triggers.resourceType).toBe('compose:record')
  })

  it('trigger with stepID creates an edge to the target step', () => {
    const wf = makeWorkflow([makeStep()])
    const { edges } = decodeWorkflow(wf, [makeTrigger()])
    expect(edges.length).toBeGreaterThan(0)
    const te = edges[0]
    expect(te.source).toBe('TR1')
    expect(te.target).toBe('10')
  })

  it('places a swimlane child at its stored parent-relative position', () => {
    const parent = makeStep({
      stepID: '100',
      kind: 'visual',
      meta: { visual: { id: '100', xywh: [200, 300, 400, 240], parent: '1' } },
    })
    const child = makeStep({
      stepID: '101',
      meta: { visual: { id: '101', xywh: [50, 50, 200, 80], parent: '100' } },
    })
    const { nodes } = decodeWorkflow(makeWorkflow([parent, child]), [])
    const childNode = nodes.find(n => n.id === '101')
    expect(childNode.parentNode).toBe('100')
    expect(childNode.position).toEqual({ x: 50, y: 50 })
  })

  it('orphaned child (missing parent) is promoted to top-level', () => {
    const child = makeStep({
      stepID: '200',
      meta: { visual: { id: '200', xywh: [100, 100, 200, 80], parent: '999' } },
    })
    const { nodes } = decodeWorkflow(makeWorkflow([child]), [])
    expect(nodes[0].parentNode).toBeUndefined()
  })
})

// ─── encodeWorkflow ───────────────────────────────────────────────────────────

describe('encodeWorkflow', () => {
  it('converts nodes back to steps', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes, edges } = decodeWorkflow(wf, [])
    const { steps } = encodeWorkflow(nodes, edges)
    expect(steps).toHaveLength(1)
    expect(steps[0].kind).toBe('function')
    expect(steps[0].ref).toBe('some-fn')
    expect(steps[0].meta.label).toBe('My step')
  })

  it('encodes legacy "workflow" kind as "exec-workflow"', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes, edges } = decodeWorkflow(wf, [])
    nodes[0].data.kind = 'workflow'
    const { steps } = encodeWorkflow(nodes, edges)
    expect(steps[0].kind).toBe('exec-workflow')
  })

  it('encodes edges as paths with mxGraph style', () => {
    const step1 = makeStep({
      stepID: '1',
      meta: { visual: { id: '1', xywh: [0, 0, 200, 80], parent: '1' } },
    })
    const step2 = makeStep({
      stepID: '2',
      meta: { visual: { id: '2', xywh: [300, 0, 200, 80], parent: '1' } },
    })
    const { nodes, edges } = decodeWorkflow(
      makeWorkflow(
        [step1, step2],
        [
          {
            parentID: '1',
            childID: '2',
            expr: '',
            meta: { visual: { id: 'E1', style: '', points: [], parent: '1' } },
          },
        ],
      ),
      [],
    )
    edges[0].sourceHandle = 'source-right'
    edges[0].targetHandle = 'target-left'
    const { paths } = encodeWorkflow(nodes, edges)
    expect(paths[0].meta.visual.style).toContain('exitX=1')
    expect(paths[0].meta.visual.style).toContain('exitY=0.5')
    expect(paths[0].meta.visual.style).toContain('entryX=0')
    expect(paths[0].meta.visual.style).toContain('entryY=0.5')
  })

  it('trigger nodes become trigger entries, not steps', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes, edges } = decodeWorkflow(wf, [makeTrigger()])
    const { steps, triggers } = encodeWorkflow(nodes, edges)
    const triggerStepInSteps = steps.find(s => s.kind === 'trigger')
    expect(triggerStepInSteps).toBeUndefined()
    expect(triggers).toHaveLength(1)
    expect(triggers[0].resourceType).toBe('compose:record')
  })

  it('trigger edges are stored in trigger.meta.visual.edges, not paths', () => {
    const wf = makeWorkflow([makeStep()])
    const { nodes, edges } = decodeWorkflow(wf, [makeTrigger()])
    const { paths, triggers } = encodeWorkflow(nodes, edges)
    // No path should have a trigger node as source
    const triggerNode = nodes.find(n => n.type === 'trigger')
    const pathFromTrigger = paths.find(p => p.parentID === triggerNode.id)
    expect(pathFromTrigger).toBeUndefined()
    // Instead, the edge is in the trigger's visual edges
    expect(triggers[0].meta.visual.edges).toHaveLength(1)
  })

  it('stores a swimlane child relative to its parent', () => {
    const nodes = [
      {
        id: '100',
        type: 'visual',
        position: { x: 200, y: 300 },
        data: { stepID: '100', kind: 'visual', ref: 'swimlane', width: 400, height: 240 },
      },
      {
        id: '101',
        type: 'workflow',
        position: { x: 50, y: 50 },
        parentNode: '100',
        data: { stepID: '101', kind: 'expressions' },
      },
    ]
    const { steps } = encodeWorkflow(nodes, [])
    const childVisual = steps.find(s => s.stepID === '101').meta.visual
    expect(childVisual.parent).toBe('100')
    expect(childVisual.xywh.slice(0, 2)).toEqual([50, 50])
  })

  it('stores a child whose parent is gone at the top level', () => {
    const nodes = [
      {
        id: '101',
        type: 'workflow',
        position: { x: 50, y: 50 },
        parentNode: '999',
        data: { stepID: '101', kind: 'expressions' },
      },
    ]
    const { steps } = encodeWorkflow(nodes, [])
    expect(steps[0].meta.visual.parent).toBe('1')
    expect(steps[0].meta.visual.xywh.slice(0, 2)).toEqual([50, 50])
  })
})

// ─── Full round-trip ──────────────────────────────────────────────────────────

describe('full decode → encode round-trip', () => {
  it('steps survive without mutation', () => {
    const wf = makeWorkflow(
      [
        makeStep(),
        makeStep({
          stepID: '20',
          kind: 'termination',
          meta: { visual: { id: '20', xywh: [400, 200, 200, 80], parent: '1' } },
        }),
      ],
      [
        {
          parentID: '10',
          childID: '20',
          expr: 'ok',
          meta: {
            visual: {
              id: 'P1',
              style: 'exitX=0.5;exitY=1;exitDx=0;exitDy=0;entryX=0.5;entryY=0;entryDx=0;entryDy=0;',
              points: [],
              parent: '1',
            },
          },
        },
      ],
    )

    const { nodes, edges } = decodeWorkflow(wf, [])
    const { steps, paths } = encodeWorkflow(nodes, edges)

    expect(steps.find(s => s.stepID === '10')?.kind).toBe('function')
    expect(steps.find(s => s.stepID === '20')?.kind).toBe('termination')
    expect(paths[0].expr).toBe('ok')
    expect(paths[0].parentID).toBe('10')
    expect(paths[0].childID).toBe('20')
  })

  it('trigger round-trip preserves resourceType and eventType', () => {
    const wf = makeWorkflow([makeStep()])
    const trigger = makeTrigger()
    const { nodes, edges } = decodeWorkflow(wf, [trigger])
    const { triggers } = encodeWorkflow(nodes, edges)
    expect(triggers[0].resourceType).toBe('compose:record')
    expect(triggers[0].eventType).toBe('afterCreate')
  })

  it('snapCoord: off-by-small value snaps to nearest handle', () => {
    // Simulate an mxGraph-written style with a slightly off coordinate
    // (e.g., a user dragged to exitX=0.247 instead of 0.25)
    const step1 = makeStep({
      stepID: '1',
      meta: { visual: { id: '1', xywh: [0, 0, 200, 80], parent: '1' } },
    })
    const step2 = makeStep({
      stepID: '2',
      meta: { visual: { id: '2', xywh: [300, 0, 200, 80], parent: '1' } },
    })
    const wf = makeWorkflow(
      [step1, step2],
      [
        {
          parentID: '1',
          childID: '2',
          expr: '',
          meta: {
            visual: {
              id: 'E1',
              style:
                'exitX=0.247;exitY=1;exitDx=0;exitDy=0;entryX=0.5;entryY=0;entryDx=0;entryDy=0;',
              points: [],
              parent: '1',
            },
          },
        },
      ],
    )
    const { edges } = decodeWorkflow(wf, [])
    // 0.247 should snap to 0.25 → source-bottom-left
    expect(edges[0].sourceHandle).toBe('source-bottom-left')
  })

  it('unknown coords fall back to defaults', () => {
    const step1 = makeStep({
      stepID: '1',
      meta: { visual: { id: '1', xywh: [0, 0, 200, 80], parent: '1' } },
    })
    const step2 = makeStep({
      stepID: '2',
      meta: { visual: { id: '2', xywh: [300, 0, 200, 80], parent: '1' } },
    })
    const wf = makeWorkflow(
      [step1, step2],
      [
        {
          parentID: '1',
          childID: '2',
          expr: '',
          meta: { visual: { id: 'E1', style: '', points: [], parent: '1' } },
        },
      ],
    )
    const { edges } = decodeWorkflow(wf, [])
    // No style → no handle set (null)
    expect(edges[0].sourceHandle).toBeNull()
    expect(edges[0].targetHandle).toBeNull()
  })
})

describe('node size on the grid', () => {
  // A step is a fixed grid-aligned box, so an old workflow's stored size is
  // whatever the default was the day it was drawn.
  it('re-encodes a step at the current box, not the size it was saved with', () => {
    const wf = makeWorkflow([
      makeStep({
        stepID: '10',
        meta: { visual: { id: '10', xywh: [64, 32, 180, 64], parent: '1' } },
      }),
    ])

    const { nodes, edges } = decodeWorkflow(wf, [])

    expect(nodes[0].data.width).toBeUndefined()
    expect(nodes[0].data.height).toBeUndefined()

    const { steps } = encodeWorkflow(nodes, edges)
    const [, , w, h] = steps[0].meta.visual.xywh

    expect([w, h]).toEqual([STEP_NODE.width, STEP_NODE.height])
  })

  // A visual node is the one kind a user can resize, so its size is real data.
  it('keeps a resizable visual node at the size it was saved with', () => {
    const wf = makeWorkflow([
      makeStep({
        stepID: '20',
        kind: 'visual',
        ref: 'swimlane',
        meta: { visual: { id: '20', xywh: [0, 0, 640, 288], parent: '1' } },
      }),
    ])

    const { nodes, edges } = decodeWorkflow(wf, [])

    expect(nodes[0].data.width).toBe(640)

    const { steps } = encodeWorkflow(nodes, edges)

    expect(steps[0].meta.visual.xywh.slice(2)).toEqual([640, 288])
  })

  it('falls back to the current box when a step has no stored size at all', () => {
    const wf = makeWorkflow([
      makeStep({ stepID: '30', meta: { visual: { id: '30', parent: '1' } } }),
    ])

    const { nodes, edges } = decodeWorkflow(wf, [])
    const { steps } = encodeWorkflow(nodes, edges)

    expect(steps[0].meta.visual.xywh.slice(2)).toEqual([STEP_NODE.width, STEP_NODE.height])
  })

  it('sizes a visual node with no stored size at the content default', () => {
    const wf = makeWorkflow([
      makeStep({
        stepID: '40',
        kind: 'visual',
        ref: 'content',
        meta: { visual: { id: '40', parent: '1' } },
      }),
    ])

    const { nodes } = decodeWorkflow(wf, [])

    expect(nodes[0].style).toEqual({
      width: `${VISUAL_NODE.content.width}px`,
      height: `${VISUAL_NODE.content.height}px`,
    })
  })
})

// ─── Corteza data ─────────────────────────────────────────────────────────────

describe('a workflow stored by Corteza', () => {
  // Steps inside a swimlane as Corteza 2026.9 stores them: mxGraph geometry,
  // xywh relative to the swimlane.
  const corteza = {
    steps: [
      {
        stepID: '50',
        kind: 'visual',
        ref: 'swimlane',
        meta: {
          visual: {
            defaultName: false,
            edges: null,
            id: '50',
            parent: '1',
            value: 'Lane',
            xywh: [400, 300, 700, 260],
          },
        },
      },
      {
        stepID: '51',
        kind: 'expressions',
        ref: '',
        meta: {
          visual: {
            defaultName: false,
            edges: null,
            id: '51',
            parent: '50',
            value: 'Inside',
            xywh: [60, 80, 200, 80],
          },
        },
      },
      {
        stepID: '52',
        kind: 'termination',
        ref: '',
        meta: {
          visual: {
            defaultName: false,
            edges: null,
            id: '52',
            parent: '50',
            value: 'End',
            xywh: [400, 80, 200, 80],
          },
        },
      },
    ],
    paths: [
      {
        parentID: '51',
        childID: '52',
        meta: {
          visual: { id: '53', parent: '1', points: null, style: null, value: '' },
        },
      },
    ],
  }

  it('draws steps inside their swimlane', () => {
    const { nodes } = decodeWorkflow(corteza, [])
    const inside = nodes.find(n => n.id === '51')
    expect(inside.parentNode).toBe('50')
    expect(inside.position).toEqual({ x: 60, y: 80 })
  })

  it('keeps every step where Corteza put it after a save', () => {
    const { nodes, edges } = decodeWorkflow(corteza, [])
    const { steps } = encodeWorkflow(nodes, edges)
    corteza.steps.forEach(({ stepID, meta }) => {
      const saved = steps.find(s => s.stepID === stepID).meta.visual
      expect(saved.parent).toBe(meta.visual.parent)
      expect(saved.xywh.slice(0, 2)).toEqual(meta.visual.xywh.slice(0, 2))
    })
  })
})
