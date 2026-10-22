import { describe, it, expect, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

// A TAQ with several triggers: another trigger starts what the first one
// starts, and the steps read trigger values from whichever started the run.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: Record<string, unknown>) => (p ? `${k} ${JSON.stringify(p)}` : k),
  }),
}))
vi.mock('vue-router', () => ({
  useRouter: () => ({ replace: vi.fn(), currentRoute: { value: { params: { id: '7' } } } }),
}))

const store = {
  functions: [],
  triggers: [
    {
      eventType: 'onManual',
      resourceType: 'compose:record',
      meta: { short: 'Manual' },
      properties: [
        { name: 'record', type: 'ComposeRecord' },
        { name: 'page', type: 'ComposePage' },
      ],
    },
    {
      eventType: 'afterUpdate',
      resourceType: 'compose:record',
      meta: { short: 'After Record Update' },
      properties: [
        { name: 'record', type: 'ComposeRecord' },
        { name: 'oldRecord', type: 'ComposeRecord' },
      ],
    },
  ],
  updateInList: () => {},
  ensureCatalog: vi.fn(async () => {}),
}
vi.mock(import('@planetcrust/human-vue'), async importOriginal => ({
  ...(await importOriginal()),
  withMinDuration: (p: Promise<unknown>) => p,
  useAutomationStore: () => store,
}))

import { useFlowEditor } from './useFlowEditor'

const taq = (automationID: string) => ({
  automationID,
  enabled: true,
  meta: { short: `TAQ ${automationID}` },
  triggers: [
    {
      triggerID: '1',
      handle: 'trigger_1',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'onManual',
      meta: { short: 'Recheck button' },
    },
  ],
  steps: [
    {
      stepID: '2',
      handle: 'step_2',
      kind: 'function',
      ref: 'fnA',
      arguments: [{ argumentName: 'record', scope: 'trigger_1', expr: 'record', type: 'Any' }],
    },
  ],
  paths: [{ parentID: '1', childID: '2' }],
})

const afterUpdate = {
  id: 'afterUpdate',
  type: 'trigger',
  eventType: 'afterUpdate',
  resourceType: 'compose:record',
  label: 'Wishlist entry changed',
}

const fnNode = { id: 'fnA', type: 'function', kind: 'function', ref: 'fnA', label: 'Look up' }

function editorWith(read: (id: string) => Promise<unknown>) {
  const automationAPI = {
    ngAutomationRead: vi.fn(({ automationID }: { automationID: string }) => read(automationID)),
    ngAutomationCreate: vi.fn(async (d: unknown) => d),
    ngAutomationUpdate: vi.fn(async (d: unknown) => d),
  }
  let editor!: ReturnType<typeof useFlowEditor>
  mount(
    defineComponent({
      setup() {
        editor = useFlowEditor()
        return () => null
      },
    }),
    { global: { provide: { $AutomationAPI: automationAPI, $SystemAPI: {}, $toast: null } } },
  )
  return { editor, automationAPI }
}

async function loaded() {
  const env = editorWith(async id => taq(id))
  await env.editor.load('101')
  await flushPromises()
  return env
}

const stepArgs = (editor: ReturnType<typeof useFlowEditor>) =>
  editor.nodes.value.find(n => n.data?.stepID === '2')!.data!.arguments as any[]

describe('useFlowEditor with several triggers', () => {
  it('starts the existing flow from an added trigger', async () => {
    const { editor, automationAPI } = await loaded()

    const added = editor.addNode(afterUpdate as any, { trigger: true })!
    await flushPromises()

    expect(editor.nodes.value.filter(n => n.type === 'trigger')).toHaveLength(2)
    expect(editor.edges.value.filter(e => e.target === 'step_2').map(e => e.source)).toEqual(
      expect.arrayContaining(['trigger_1', added.id]),
    )

    await editor.save()
    const saved = automationAPI.ngAutomationUpdate.mock.calls[0][0] as any
    expect(saved.triggers).toHaveLength(2)
    expect(saved.paths.filter((p: any) => p.childID === '2')).toHaveLength(2)
  })

  it('reads trigger values from whichever trigger started the run once there are two', async () => {
    const { editor, automationAPI } = await loaded()
    expect(stepArgs(editor)[0].scope).toBe('trigger_1')

    editor.addNode(afterUpdate as any, { trigger: true })
    await flushPromises()
    expect(stepArgs(editor)[0].scope).toBe('global')

    await editor.save()
    const saved = automationAPI.ngAutomationUpdate.mock.calls[0][0] as any
    expect(saved.steps.find((s: any) => s.stepID === '2').arguments[0].scope).toBe('global')
  })

  it('names the remaining trigger again when the other is deleted', async () => {
    const { editor } = await loaded()
    const added = editor.addNode(afterUpdate as any, { trigger: true })!
    await flushPromises()

    editor.deleteNode(editor.nodes.value.find(n => n.id === added.id)!)
    await flushPromises()

    expect(editor.nodes.value.filter(n => n.type === 'trigger')).toHaveLength(1)
    expect(stepArgs(editor)[0].scope).toBe('trigger_1')
    expect(editor.nodes.value.some(n => n.data?.stepID === '2')).toBe(true)
  })

  it('offers one Trigger group, marking what only some triggers provide', async () => {
    const { editor } = await loaded()
    editor.addNode(afterUpdate as any, { trigger: true })
    await flushPromises()

    const groups = editor.getUpstreamResults('step_2')
    const triggerGroups = groups.filter(
      g => g.handle.startsWith('trigger_') || g.handle === 'global',
    )
    expect(triggerGroups.map(g => g.handle)).toEqual(['global'])

    const props = Object.fromEntries(
      (triggerGroups[0] as any).properties.map((p: any) => [p.sourceName, p.availability]),
    )
    expect(props.record).toBeUndefined()
    expect(props.page).toContain('builder.referencePanel.notFrom')
    expect(props.page).toContain('Wishlist entry changed')
    expect(props.oldRecord).toContain('Recheck button')
  })

  it('adds a step for every trigger where their lanes join', async () => {
    const { editor } = await loaded()
    const added = editor.addNode(afterUpdate as any, { trigger: true })!
    await flushPromises()

    const step = editor.addNode(fnNode as any, { join: 'step_2' })!
    await flushPromises()

    const into = (id: string) =>
      editor.edges.value
        .filter(e => e.target === id)
        .map(e => e.source)
        .sort()
    expect(into(step.id)).toEqual(['trigger_1', added.id].sort())
    expect(into('step_2')).toEqual([step.id])
  })

  it('adds a step on one lane that the other triggers skip', async () => {
    const { editor } = await loaded()
    const added = editor.addNode(afterUpdate as any, { trigger: true })!
    await flushPromises()

    const lane = editor.edges.value.find(e => e.source === 'trigger_1' && e.target === 'step_2')!
    const step = editor.addNode(fnNode as any, {
      edgeId: lane.id,
      source: lane.source,
      target: lane.target,
    })!
    await flushPromises()

    const into = (id: string) =>
      editor.edges.value
        .filter(e => e.target === id)
        .map(e => e.source)
        .sort()
    expect(into(step.id)).toEqual(['trigger_1'])
    expect(into('step_2')).toEqual([step.id, added.id].sort())
  })
})

// Two triggers whose lanes join at step_2; step_5 runs only after trigger_1
const lanes = (automationID: string) => ({
  ...taq(automationID),
  triggers: [
    ...taq(automationID).triggers,
    {
      triggerID: '4',
      handle: 'trigger_4',
      enabled: true,
      resourceType: 'compose:record',
      eventType: 'afterUpdate',
      meta: { short: 'Wishlist entry changed' },
    },
  ],
  steps: [
    ...taq(automationID).steps,
    {
      stepID: '5',
      handle: 'step_5',
      kind: 'function',
      ref: 'fnA',
      arguments: [{ argumentName: 'record', scope: 'trigger_1', expr: 'record', type: 'Any' }],
    },
  ],
  paths: [
    { parentID: '1', childID: '5' },
    { parentID: '5', childID: '2' },
    { parentID: '4', childID: '2' },
  ],
})

describe('useFlowEditor with a step for one trigger', () => {
  async function loadedLanes() {
    const env = editorWith(async id => lanes(id))
    await env.editor.load('102')
    await flushPromises()
    return env
  }

  const argsOf = (editor: ReturnType<typeof useFlowEditor>, stepID: string) =>
    editor.nodes.value.find(n => n.data?.stepID === stepID)!.data!.arguments as any[]

  it('keeps a lane step on its own trigger and joins the rest to any trigger', async () => {
    const { editor } = await loadedLanes()

    editor.addNode({ ...afterUpdate, label: 'Third' } as any, { trigger: true })
    await flushPromises()

    expect(argsOf(editor, '5')[0].scope).toBe('trigger_1')
    expect(argsOf(editor, '2')[0].scope).toBe('global')
  })

  it('connects another trigger to the join, not to a lane step', async () => {
    const { editor } = await loadedLanes()

    const added = editor.addNode(afterUpdate as any, { trigger: true })!
    await flushPromises()

    expect(editor.edges.value.filter(e => e.source === added.id).map(e => e.target)).toEqual([
      'step_2',
    ])
  })

  it("offers a lane step only its own trigger's values", async () => {
    const { editor } = await loadedLanes()
    const handles = editor.getUpstreamResults('step_5').map(g => g.handle)
    expect(handles).toContain('trigger_1')
    expect(handles).not.toContain('global')
    expect(handles).not.toContain('trigger_4')

    const merged = editor.getUpstreamResults('step_2').find(g => g.handle === 'global') as any
    expect(merged.description).toContain('"count":2')
  })
})

describe('useFlowEditor with one trigger', () => {
  it('keeps one trigger as its own group', async () => {
    const { editor } = await loaded()
    const groups = editor.getUpstreamResults('step_2')
    expect(groups.map(g => g.handle)).toContain('trigger_1')
    expect(groups.map(g => g.handle)).not.toContain('global')
  })
})
