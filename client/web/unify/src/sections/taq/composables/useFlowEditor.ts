import { automation } from '@planetcrust/human-js'
import type {
  StackFrame,
  ExecutionResult,
  TraceStatus,
} from '@planetcrust/human-js/src/automation/types/trace'
import { useSaveConflict, withMinDuration } from '@planetcrust/human-vue'
import type { IconDef } from '@planetcrust/human-js/src/automation/types/icon'
import { DEFAULT_ICONS, branchIcon } from '@planetcrust/human-js/src/automation/types/icon'
import type { Edge, Node } from '@vue-flow/core'
import { computed, inject, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { useAutomationStore } from '@planetcrust/human-vue'
import { hueOfHeading, stepTile, triggerTile } from '@/sections/taq/config/categories'
import { triggerReads } from '@/sections/taq/utils/trigger-reads'
import { describeRunError } from '@/sections/taq/utils/run-error'
import { indexTrace, traceFrameFor } from '@/sections/taq/utils/trace-path'
import {
  ANY_TRIGGER_SCOPE,
  rebindArguments,
  rebindCondition,
  toWireArguments,
  toWireCondition,
} from '@/sections/taq/utils/reference-binding'
import {
  applyDagreLayout,
  automationToVueFlow,
  flowLabels,
  type FlowNodeData,
  type NodeHeights,
} from '@/sections/taq/utils/taq-parser'

const { NgAutomation } = automation
type NgAutomationInstance = InstanceType<typeof NgAutomation>

interface TaqSettings {
  meta: NgAutomationInstance['meta']
  labels: NgAutomationInstance['labels']
  runAs: NgAutomationInstance['runAs']
  enabled: NgAutomationInstance['enabled']
}

// The wire shape of a save: the TAQ's own fields plus the graph rebuilt from
// the canvas.
interface TaqPayload {
  automationID: NgAutomationInstance['automationID']
  projectID: NgAutomationInstance['projectID']
  handle: NgAutomationInstance['handle']
  labels: NgAutomationInstance['labels']
  meta: NgAutomationInstance['meta']
  enabled: NgAutomationInstance['enabled']
  keepSessions: NgAutomationInstance['keepSessions']
  triggers: any[]
  steps: any[]
  paths: any[]
  runAs: NgAutomationInstance['runAs']
  ownedBy: NgAutomationInstance['ownedBy']
}

interface InsertionPoint {
  first?: boolean
  // another trigger, starting the flow the existing ones start
  trigger?: boolean
  edgeId?: string
  source?: string
  target?: string
  // where the triggers' lanes meet: a step every trigger runs, ahead of this node
  join?: string
}

interface NodeType {
  id: string
  type: string
  label: string
  description?: string
  icon?: IconDef
  ref?: string
  kind?: string
  eventType?: string
  resourceType?: string
}

/**
 * Composable for managing the flow editor state and operations.
 * Handles automation loading/saving, node manipulation, and undo/redo.
 */
export function useFlowEditor() {
  const $AutomationAPI = inject<any>('$AutomationAPI')
  const $SystemAPI = inject<any>('$SystemAPI')
  const $toast = inject<any>('$toast')
  const { t } = useI18n()
  const router = useRouter()

  // Core automation state
  const automation = ref<NgAutomationInstance>(new NgAutomation())
  // Status of the project revision the TAQ belongs to; '' for none.
  const projectStatus = ref('')
  // The name of the TAQ's project, '' outside a project.
  const projectName = ref('')
  // The namespace of the TAQ's project revision, '' outside a project.
  const projectNamespaceID = ref('')
  const loading = ref(false)
  // The server's message when the TAQ could not be loaded, '' otherwise.
  const loadError = ref('')
  const saving = ref(false)
  const running = ref(false)

  // Trace state
  const traceFrames = ref<StackFrame[]>([])
  const traceExecution = ref<ExecutionResult | null>(null)
  const traceStatus = ref<TraceStatus>('idle')

  // VueFlow state
  const nodes = ref<Node<FlowNodeData>[]>([])
  const edges = ref<Edge[]>([])

  // Rendered node heights the canvas reports; the layout spaces ranks by them
  const nodeHeights = ref<NodeHeights>({})

  // History for undo/redo
  const history = ref<string[]>([])
  const historyIndex = ref(-1)
  const lastSavedHistoryIndex = ref(0)

  // Computed
  const isDirty = computed(() => historyIndex.value !== lastSavedHistoryIndex.value)
  const canUndo = computed(() => historyIndex.value > 0)
  const canRedo = computed(() => historyIndex.value < history.value.length - 1)
  const automationId = computed(() => automation.value.automationID)
  // A new TAQ carries ID '0' until its first save.
  const isSaved = computed(() => !!automationId.value && automationId.value !== '0')
  const isEmpty = computed(() => nodes.value.length === 0)

  const name = computed(() => automation.value.meta?.short || t('builder.newTaq'))
  const enabled = computed(() => automation.value.enabled ?? false)

  // The TAQ's own settings, kept in undo history next to the graph and saved
  // with it.
  function settingsSnapshot(): TaqSettings {
    const a = automation.value
    return {
      meta: { ...a.meta },
      labels: { ...a.labels },
      runAs: a.runAs,
      enabled: a.enabled,
    }
  }

  function applySettings(settings?: TaqSettings) {
    if (!settings) return
    automation.value.meta = { ...settings.meta }
    automation.value.labels = { ...settings.labels }
    automation.value.runAs = settings.runAs
    automation.value.enabled = settings.enabled
  }

  function updateSettings(update: Partial<TaqSettings>) {
    if (readOnly.value) return
    applySettings({ ...settingsSnapshot(), ...update })
    saveToHistory()
  }

  // History management
  function historyEntry() {
    return JSON.stringify({
      nodes: nodes.value,
      edges: edges.value,
      settings: settingsSnapshot(),
    })
  }

  function saveToHistory() {
    const state = historyEntry()
    history.value = history.value.slice(0, historyIndex.value + 1)
    history.value.push(state)
    // Cap history to prevent unbounded memory growth
    const MAX_HISTORY = 100
    if (history.value.length > MAX_HISTORY) {
      const excess = history.value.length - MAX_HISTORY
      history.value = history.value.slice(excess)
      historyIndex.value -= excess
      lastSavedHistoryIndex.value = Math.max(0, lastSavedHistoryIndex.value - excess)
    }
    historyIndex.value = history.value.length - 1
  }

  function undo() {
    if (readOnly.value) return
    if (!canUndo.value) return
    historyIndex.value--
    const state = JSON.parse(history.value[historyIndex.value])
    nodes.value = state.nodes
    edges.value = state.edges
    applySettings(state.settings)
  }

  function redo() {
    if (readOnly.value) return
    if (!canRedo.value) return
    historyIndex.value++
    const state = JSON.parse(history.value[historyIndex.value])
    nodes.value = state.nodes
    edges.value = state.edges
    applySettings(state.settings)
  }

  // A TAQ of a project revision that is not a draft cannot be saved.
  const locked = computed(() => !!projectStatus.value && projectStatus.value !== 'draft')

  // What the server lets the signed-in user do on the loaded TAQ: change it
  // and run it. Only a flag the server sends as false takes the right away;
  // a TAQ not saved yet is the create right's, checked where it is opened.
  const access = ref({ change: true, run: true })
  const accessOf = (response: any) => ({
    change: response?.canUpdateNgAutomation !== false,
    run: response?.canExecuteNgAutomation !== false,
  })
  const mayRun = computed(() => access.value.run)

  // Nothing on the builder changes the TAQ while its version is locked or
  // the person may not change it.
  const readOnly = computed(() => locked.value || !access.value.change)

  // Reads the status of the TAQ's project; a project that cannot be read counts
  // as locked.
  let projectStatusRequest = 0
  async function loadProjectStatus(projectID?: string) {
    const request = ++projectStatusRequest
    projectStatus.value = ''
    projectName.value = ''
    projectNamespaceID.value = ''
    if (!projectID || projectID === '0') return

    let status = 'unknown'
    let name = ''
    let namespaceID = ''
    try {
      const project = await $SystemAPI.projectRead({ projectID })
      status = project?.status || 'unknown'
      name = project?.meta?.short || project?.name || ''
      const ns = String(project?.config?.namespaceID || '')
      namespaceID = ns === '0' ? '' : ns
    } catch (e) {
      console.error('Failed to load the automation project:', e)
    }

    if (request === projectStatusRequest) {
      projectStatus.value = status
      projectName.value = name
      projectNamespaceID.value = namespaceID
    }
  }

  // Load automation from API; only the latest request applies. A failed load
  // leaves nothing to edit and keeps the server's message in loadError.
  let loadRequest = 0
  async function load(id: string) {
    const request = ++loadRequest
    loading.value = true
    loadError.value = ''
    try {
      const response = await withMinDuration($AutomationAPI.ngAutomationRead({ automationID: id }))
      if (request !== loadRequest) return
      const loaded = new NgAutomation(response)
      const store = useAutomationStore()
      await Promise.all([
        loadProjectStatus(loaded.projectID),
        store.ensureCatalog(loaded.projectID),
      ])
      if (request !== loadRequest) return
      automation.value = loaded
      access.value = accessOf(response)
      clearTrace()

      // Convert to VueFlow format (catalog resolves icons inline)
      const state = automationToVueFlow(
        automation.value,
        flowLabels(t),
        { functions: store.functions, triggers: store.triggers },
        nodeHeights.value,
      )
      nodes.value = state.nodes
      edges.value = state.edges
      history.value = []
      historyIndex.value = -1

      nextTick(() => {
        saveToHistory()
        lastSavedHistoryIndex.value = historyIndex.value
      })
    } catch (e: any) {
      if (request !== loadRequest) return
      console.error('Failed to load automation:', e)
      automation.value = new NgAutomation()
      access.value = accessOf(null)
      clearTrace()
      nodes.value = []
      edges.value = []
      history.value = []
      historyIndex.value = -1
      lastSavedHistoryIndex.value = -1
      loadError.value = e?.message || t('builder.toast.loadError.detail')
    } finally {
      if (request === loadRequest) loading.value = false
    }
  }

  // Save automation to API
  async function save() {
    if (readOnly.value || loadError.value) return automation.value

    saving.value = true
    try {
      // Build triggers and steps from nodes while preserving existing data
      const triggers: any[] = []
      const steps: any[] = []

      // Map to track VueFlow node ID -> backend ID for path generation
      const nodeIdToBackendId = new Map<string, string>()

      // Compute the highest existing ID across all nodes to use as a baseline
      // for minting new IDs, so we never collide with existing scope references.
      let nextNewID = nodes.value.reduce((max, node) => {
        const data = node.data as FlowNodeData
        const id = parseInt((node.type === 'trigger' ? data.triggerID : data.stepID) || '0', 10)
        return isNaN(id) ? max : Math.max(max, id)
      }, 0)

      // Helper to process a node into trigger or step.
      // Preserves the existing backend ID for already-saved nodes; only assigns
      // a fresh ID (above the current max) to nodes that don't have one yet.
      // This ensures stored scope references (e.g. "step_2") stay valid across saves.
      const processNode = (node: Node<FlowNodeData>) => {
        const data = node.data as FlowNodeData

        let backendID: string
        if (node.type === 'trigger') {
          if (data.triggerID && data.triggerID !== '0') {
            backendID = data.triggerID
          } else {
            nextNewID++
            backendID = String(nextNewID)
          }
        } else {
          if (data.stepID && data.stepID !== '0') {
            backendID = data.stepID
          } else {
            nextNewID++
            backendID = String(nextNewID)
          }
        }

        nodeIdToBackendId.set(node.id, backendID)

        if (node.type === 'trigger') {
          const existing = automation.value.triggers?.find(
            (t: any) => t.triggerID === data.triggerID,
          )
          triggers.push({
            triggerID: backendID,
            handle: existing?.handle || `trigger_${backendID}`,
            enabled: existing?.enabled ?? true,
            resourceType: data.resourceType || existing?.resourceType || '',
            eventType: data.nodeType || existing?.eventType || '',
            constraints: data.constraints || existing?.constraints || [],
            inputSchema: data.inputSchema || existing?.inputSchema || [],
            meta: {
              short: data.label,
              description: data.description || '',
            },
            input: data.config || existing?.input || {},
          })
        } else {
          const existing = automation.value.steps?.find((s: any) => s.stepID === data.stepID)

          let kind = 'function'
          if (node.type === 'end') {
            kind = 'termination'
          } else if (node.type === 'branch') {
            kind = data.nodeType || 'gatewayExclusive'
          } else if (node.type === 'iterator') {
            kind = 'iterator'
          }

          steps.push({
            stepID: backendID,
            handle: existing?.handle || `step_${backendID}`,
            kind,
            ref: node.type === 'end' ? 'termination' : data.nodeType || existing?.ref || '',
            meta: {
              short: node.type === 'end' ? t('builder.nodes.end') : data.label,
              description: data.description || '',
            },
            arguments: toWireArguments(data.arguments || existing?.arguments),
          })
        }
      }

      const incomingTargets = new Set(edges.value.map(e => e.target))

      // Process in order: 1) triggers, 2) terminations, 3) other steps
      nodes.value.filter(n => n.type === 'trigger').forEach(processNode)
      nodes.value.filter(n => n.type === 'end' && incomingTargets.has(n.id)).forEach(processNode)
      nodes.value
        .filter(n => n.type !== 'trigger' && n.type !== 'end' && n.type !== 'loop')
        .forEach(processNode)

      // Derive paths from edges (including paths to termination steps)
      // Filter out any invalid or duplicate edges
      const seenEdges = new Set<string>()
      const paths = edges.value
        .map(edge => {
          const sourceId = nodeIdToBackendId.get(edge.source)
          const targetId = nodeIdToBackendId.get(edge.target)

          if (!sourceId || !targetId) return null

          // Skip duplicates
          const edgeKey = `${sourceId}_${targetId}_${edge.sourceHandle || ''}`
          if (seenEdges.has(edgeKey)) return null
          seenEdges.add(edgeKey)

          // Include condition data for gateway paths
          const condition = toWireCondition(edge.data?.condition || null)
          return {
            parentID: sourceId,
            childID: targetId,
            handle: `path_${sourceId}_${targetId}`,
            ...(condition ? { condition } : {}),
            meta: {},
          }
        })
        .filter(Boolean)

      const dataToSave: TaqPayload = {
        automationID: automation.value.automationID,
        projectID: automation.value.projectID,
        handle: automation.value.handle,
        labels: automation.value.labels,
        meta: automation.value.meta,
        enabled: automation.value.enabled,
        keepSessions: automation.value.keepSessions,
        triggers,
        steps,
        paths,
        runAs: automation.value.runAs,
        ownedBy: automation.value.ownedBy,
      }

      let response
      if (automation.value.automationID && automation.value.automationID !== '0') {
        pendingPayload = dataToSave
        pendingSettingsOnly = false
        response = await conflict.run()
        if (!response) return undefined
      } else {
        response = await $AutomationAPI.ngAutomationCreate(dataToSave)
      }

      return applySaved(response)
    } catch (e) {
      console.error('Failed to save automation:', e)
      $toast?.toastErrorHandler(t('builder.toast.error.summary'))(e)
      throw e
    } finally {
      saving.value = false
    }
  }

  // Takes the server's answer to a save as the loaded TAQ: graph, list entry,
  // route and history mark.
  function applySaved(response: unknown) {
    automation.value = new NgAutomation(response as Partial<NgAutomationInstance>)
    access.value = accessOf(response)

    // Reload the flow to get proper IDs from backend
    const store = useAutomationStore()
    store.updateInList(automation.value)
    const state = automationToVueFlow(
      automation.value,
      flowLabels(t),
      { functions: store.functions, triggers: store.triggers },
      nodeHeights.value,
    )
    nodes.value = state.nodes
    edges.value = state.edges

    // Update URL if this was a new automation
    if (router.currentRoute.value.params.id !== automation.value.automationID) {
      router.replace(`/taq/builder/${automation.value.automationID}`)
    }

    $toast?.toastSuccess(t('builder.toast.saved.detail'), t('builder.toast.saved.summary'))
    lastSavedHistoryIndex.value = historyIndex.value

    return automation.value
  }

  // The payload save built, kept for the conflict's overwrite, and whether it
  // carries the TAQ's settings alone.
  let pendingPayload: TaqPayload | null = null
  let pendingSettingsOnly = false

  // Saves the TAQ's own settings alone, onto the TAQ as the server holds it:
  // the canvas keeps whatever it has not saved. Another save in between opens
  // the conflict dialog, as Save does. A TAQ never saved takes them in place.
  async function saveSettings(update: Partial<TaqSettings>) {
    if (readOnly.value || loadError.value) return
    if (!isSaved.value) return updateSettings(update)

    saving.value = true
    try {
      const stored = new NgAutomation(
        await $AutomationAPI.ngAutomationRead({ automationID: automation.value.automationID }),
      )
      const settings = { ...settingsSnapshot(), ...update }
      pendingPayload = {
        automationID: stored.automationID,
        projectID: stored.projectID,
        handle: stored.handle,
        labels: settings.labels,
        meta: settings.meta,
        enabled: stored.enabled,
        keepSessions: stored.keepSessions,
        triggers: stored.triggers,
        steps: stored.steps,
        paths: stored.paths,
        runAs: settings.runAs,
        ownedBy: stored.ownedBy,
      } as TaqPayload
      pendingSettingsOnly = true
      const response = await conflict.run()
      if (response) applySavedSettings(response)
    } catch (e) {
      console.error('Failed to save the TAQ settings:', e)
      $toast?.toastErrorHandler(t('builder.toast.error.summary'))(e)
    } finally {
      saving.value = false
    }
  }

  // Takes the server's answer to a settings save: its stamp and settings, and
  // its list entry; the canvas and its undo history stay, each history entry
  // holding the saved settings so an undo cannot take them back.
  function applySavedSettings(response: unknown) {
    const saved = new NgAutomation(response as Partial<NgAutomationInstance>)
    automation.value.updatedAt = saved.updatedAt
    applySettings({
      meta: saved.meta,
      labels: saved.labels,
      runAs: saved.runAs,
      enabled: automation.value.enabled,
    })
    const settings = settingsSnapshot()
    history.value = history.value.map(entry => {
      const state = JSON.parse(entry)
      return JSON.stringify({
        ...state,
        settings: { ...settings, enabled: state.settings?.enabled ?? settings.enabled },
      })
    })
    useAutomationStore().updateInList(saved)
    $toast?.toastSuccess(t('builder.toast.settingsSaved.detail'), t('builder.toast.saved.summary'))
  }

  // A save carries the stamp the TAQ was loaded with; another person's save in
  // between opens the conflict dialog instead of failing.
  const conflict = useSaveConflict({
    stamp: () => automation.value.updatedAt ?? automation.value.createdAt,
    save: updatedAt => $AutomationAPI.ngAutomationUpdate({ ...pendingPayload, updatedAt }),
    reload: () => load(automation.value.automationID),
    inspect: async () => {
      const a = await $AutomationAPI.ngAutomationRead({
        automationID: automation.value.automationID,
      })
      return { updatedAt: a?.updatedAt }
    },
  })

  async function handleOverwrite() {
    saving.value = true
    try {
      const saved = await conflict.overwrite()
      if (pendingSettingsOnly) applySavedSettings(saved)
      else applySaved(saved)
    } catch (e) {
      console.error('Failed to save automation:', e)
      $toast?.toastErrorHandler(t('builder.toast.error.summary'))(e)
    } finally {
      saving.value = false
    }
  }

  // Reset to empty state; a new TAQ in a project starts disabled.
  function reset({ projectID }: { projectID?: string } = {}) {
    automation.value = projectID
      ? new NgAutomation({ projectID, enabled: false })
      : new NgAutomation()
    access.value = accessOf(null)
    loadRequest++
    loading.value = false
    loadError.value = ''
    clearTrace()
    loadProjectStatus(projectID)
    nodes.value = []
    edges.value = []
    history.value = []
    historyIndex.value = -1
    nextTick(() => {
      saveToHistory()
      lastSavedHistoryIndex.value = historyIndex.value
    })
  }

  // Add a new node to the flow
  function addNode(
    nodeType: NodeType,
    insertionPoint: InsertionPoint | null,
  ): Node<FlowNodeData> | null {
    if (readOnly.value) return null
    const isBranch =
      nodeType.id === 'branch' ||
      nodeType.type === 'condition' ||
      nodeType.ref === 'gateway' ||
      nodeType.ref?.startsWith('gateway')
    const isIterator = nodeType.kind === 'iterator'
    const gatewayRef = nodeType.ref?.startsWith('gateway') ? nodeType.ref : 'gatewayExclusive'
    const isEnd = nodeType.type === 'end'
    const isTrigger = nodeType.type === 'trigger'

    // One counter for triggers and steps, above every ID in the model and on
    // the canvas: undo brings back nodes the model no longer lists.
    const ids = [
      ...(automation.value.triggers || []).map((t: any) => t.triggerID),
      ...(automation.value.steps || []).map((s: any) => s.stepID),
      ...nodes.value.flatMap(n => [n.data?.triggerID, n.data?.stepID]),
    ]
    const newId = String(
      ids.reduce((max: number, id) => {
        const num = parseInt(id, 10)
        return isNaN(num) ? max : Math.max(max, num)
      }, 0) + 1,
    )

    let newHandle: string

    const store = useAutomationStore()

    let defaultArguments: any[] = []
    let defaultConfig: Record<string, any> = {}

    if (isTrigger) {
      const dbTrigger = store.triggers.find(
        t => t.eventType === nodeType.eventType && t.resourceType === nodeType.resourceType,
      )
      if (dbTrigger?.segments) {
        dbTrigger.segments.forEach(seg => {
          seg.sections?.forEach(sec => {
            sec.elements?.forEach(el => {
              const elInput = el.input as any
              if (elInput && elInput.default !== undefined && elInput.argument) {
                defaultConfig[elInput.argument] = elInput.default
              }
            })
          })
        })
      }
    } else if (!isEnd && !isBranch) {
      const dbFunction = store.functions.find(f => f.ref === nodeType.ref)
      if (dbFunction?.segments) {
        dbFunction.segments.forEach(seg => {
          seg.sections?.forEach(sec => {
            sec.elements?.forEach(el => {
              const elInput = el.input as any
              if (elInput && elInput.default !== undefined && elInput.argument) {
                const param = dbFunction.parameters?.find(p => p.argumentName === elInput.argument)
                defaultArguments.push({
                  argumentName: elInput.argument,
                  type: param?.types?.[0] || 'Any',
                  value: elInput.default,
                })
              }
            })
          })
        })
      }
    }

    if (isTrigger) {
      newHandle = `trigger_${newId}`
      automation.value.triggers = automation.value.triggers || []
      automation.value.triggers.push({
        triggerID: newId,
        handle: newHandle,
        enabled: true,
        resourceType: nodeType.resourceType || '',
        eventType: nodeType.eventType || nodeType.ref || '',
        constraints: [],
        meta: {
          short: nodeType.label,
          description: nodeType.description || '',
        },
        input: { ...defaultConfig },
      })
    } else if (!isEnd) {
      newHandle = `step_${newId}`
      automation.value.steps = automation.value.steps || []
      automation.value.steps.push({
        stepID: newId,
        handle: newHandle,
        kind: isIterator ? 'iterator' : isBranch ? gatewayRef : 'function',
        ref: isIterator ? nodeType.ref || '' : isBranch ? gatewayRef : nodeType.ref || '',
        meta: {
          short: nodeType.label,
          description: nodeType.description || '',
        },
        arguments: [...defaultArguments],
      })
    } else {
      newHandle = `end_${newId}`
    }

    // VueFlow node ID must be unique - prefix with type
    const vueFlowNodeId = isTrigger ? `trigger_${newId}` : isEnd ? `end_${newId}` : `step_${newId}`

    // Determine VueFlow node type
    let vueFlowType: string = 'step'
    if (isBranch) vueFlowType = 'branch'
    else if (isIterator) vueFlowType = 'iterator'
    else if (isTrigger) vueFlowType = 'trigger'
    else if (isEnd) vueFlowType = 'end'

    // Create VueFlow node
    const newNode: Node<FlowNodeData> = {
      id: vueFlowNodeId,
      type: vueFlowType,
      position: { x: 0, y: 0 },
      selectable: !isEnd,
      data: {
        label: nodeType.label,
        description: nodeType.description,
        icon: nodeType.icon,
        nodeType: isBranch
          ? gatewayRef
          : isTrigger
            ? nodeType.eventType || nodeType.ref || ''
            : nodeType.ref || (isEnd ? 'end' : ''),
        config: { ...defaultConfig },
        arguments: [...defaultArguments],
        constraints: isTrigger ? [] : undefined,
        resourceType: isTrigger ? nodeType.resourceType || '' : undefined,
        ref: newHandle,
        stepID: isTrigger ? undefined : newId,
        triggerID: isTrigger ? newId : undefined,
      },
    }

    let nextNodes: typeof nodes.value = [...nodes.value]
    let nextEdges: typeof edges.value = [...edges.value]

    // The new node's edges on into `target`. A branch's second arm and an
    // iterator's body end in a node of their own.
    function edgesInto(target: string) {
      if (!isBranch && !isIterator) {
        return {
          nodes: [] as typeof nodes.value,
          edges: [
            {
              id: `${vueFlowNodeId}_${target}`,
              source: vueFlowNodeId,
              target,
              type: 'addable',
            },
          ] as typeof edges.value,
        }
      }

      const bodyEndId = String(parseInt(newId) + 1)
      const bodyEndVueId = isIterator ? `loop_${bodyEndId}` : `end_${bodyEndId}`
      const [first, second] = isIterator ? [bodyEndVueId, target] : [target, bodyEndVueId]

      return {
        nodes: [
          {
            id: bodyEndVueId,
            type: isIterator ? 'loop' : 'end',
            position: { x: 0, y: 0 },
            selectable: false,
            data: {
              label: isIterator ? t('builder.nodes.loop') : t('builder.nodes.end'),
              nodeType: isIterator ? 'loop' : 'termination',
              icon: isIterator ? undefined : DEFAULT_ICONS.END,
              config: {},
              arguments: [],
              ref: bodyEndVueId,
            },
          },
        ] as typeof nodes.value,
        edges: [
          {
            id: `${vueFlowNodeId}_0_${first}`,
            source: vueFlowNodeId,
            target: first,
            type: 'addable',
          },
          {
            id: `${vueFlowNodeId}_1_${second}`,
            source: vueFlowNodeId,
            target: second,
            type: 'addable',
          },
        ] as typeof edges.value,
      }
    }

    if (insertionPoint?.first) {
      // First node (trigger)
      nextNodes = [newNode]

      // Add end node (will be saved as termination step)
      const endId = String(parseInt(newId) + 1)
      const endVueId = `end_${endId}`

      nextNodes.push({
        id: endVueId,
        type: 'end',
        position: { x: 0, y: 0 },
        selectable: false,
        data: {
          label: t('builder.nodes.end'),
          nodeType: 'termination',
          icon: DEFAULT_ICONS.END,
          config: {},
          arguments: [],
          ref: endVueId,
        },
      })
      nextEdges = [
        {
          id: `${vueFlowNodeId}_${endVueId}`,
          source: vueFlowNodeId,
          target: endVueId,
          type: 'addable',
        },
      ]
    } else if (insertionPoint?.trigger) {
      // Another trigger: it joins where the existing triggers' lanes meet
      const entry = sharedEntry(nodes.value, edges.value)
      nextNodes.push(newNode)
      if (entry) {
        nextEdges.push({
          id: `${vueFlowNodeId}_${entry}`,
          source: vueFlowNodeId,
          target: entry,
          type: 'addable',
        })
      }
      ;({ nodes: nextNodes, edges: nextEdges } = bindTriggerReferences(nextNodes, nextEdges))
    } else if (insertionPoint?.edgeId) {
      // Insert on an edge
      const edgeIndex = edges.value.findIndex(e => e.id === insertionPoint.edgeId)
      const edge = edges.value[edgeIndex]
      if (edge && edgeIndex !== -1) {
        const out = edgesInto(edge.target)

        // Prepare new state immutably: NODES FIRST, then edges
        nextNodes = [...nodes.value, newNode, ...out.nodes]

        // Remove old edge and insert replacement at same position, then add rest
        const filteredEdges = edges.value.filter(e => e.id !== insertionPoint.edgeId)
        filteredEdges.splice(edgeIndex, 0, {
          id: `${edge.source}_${vueFlowNodeId}`,
          source: edge.source,
          target: vueFlowNodeId,
          type: 'addable',
        })
        nextEdges = [...filteredEdges, ...out.edges]
      }
    } else if (insertionPoint?.join) {
      // Insert where the lanes meet: every lane now leads into the new node
      const target = insertionPoint.join
      const out = edgesInto(target)
      nextNodes = [...nodes.value, newNode, ...out.nodes]
      nextEdges = [
        ...edges.value.map(e =>
          e.target === target
            ? { ...e, id: `${e.source}_${vueFlowNodeId}`, target: vueFlowNodeId }
            : e,
        ),
        ...out.edges,
      ]
    }

    // Re-layout nodes
    const layouted = applyDagreLayout({ nodes: nextNodes, edges: nextEdges }, nodeHeights.value)
    nodes.value = layouted.nodes
    edges.value = layouted.edges

    saveToHistory()

    // Return the layouted node for centering
    return layouted.nodes.find(n => n.id === vueFlowNodeId) || null
  }

  // Delete a node and reconnect edges
  // Termination nodes stay at leaves - when deleting a node, its termination children
  // are reconnected to the parent (not orphaned or duplicated)
  // Orphaned nodes (no incoming edges, except triggers) are cleaned up
  function deleteNode(nodeToDelete: Node<FlowNodeData>) {
    if (readOnly.value) return
    const nodeId = nodeToDelete.id

    // Remove from automation model
    if (nodeToDelete.data?.stepID) {
      automation.value.steps =
        automation.value.steps?.filter((s: any) => s.stepID !== nodeToDelete.data.stepID) || []
    }
    if (nodeToDelete.data?.triggerID) {
      automation.value.triggers =
        automation.value.triggers?.filter(
          (t: any) => t.triggerID !== nodeToDelete.data.triggerID,
        ) || []
    }

    // Handle reconnection & dynamic End nodes
    const incomingEdges = edges.value.filter(e => e.target === nodeId)
    const outgoingEdges = edges.value.filter(e => e.source === nodeId)

    // Remove node and its incident edges
    nodes.value = nodes.value.filter(n => n.id !== nodeId)
    edges.value = edges.value.filter(e => e.source !== nodeId && e.target !== nodeId)

    // If this was an End or Loop node, the parent becomes a leaf - add new termination/loop
    if (nodeToDelete.type === 'end' || nodeToDelete.type === 'loop') {
      const type = nodeToDelete.type
      incomingEdges.forEach(incoming => {
        const parentNode = nodes.value.find(n => n.id === incoming.source)
        // Check if parent still has other outgoing edges
        const parentHasOtherChildren = edges.value.some(e => e.source === incoming.source)
        if (parentNode && !parentHasOtherChildren) {
          // Parent is now a leaf, add termination or loop
          const newEndId = `${type}_${incoming.source}_${incoming.sourceHandle || 'default'}`
          nodes.value.push({
            id: newEndId,
            type: type,
            position: { x: 0, y: 0 },
            selectable: false,
            data: {
              label: type === 'loop' ? t('builder.nodes.loop') : t('builder.nodes.end'),
              nodeType: type === 'loop' ? 'loop' : 'termination',
              icon: type === 'loop' ? undefined : DEFAULT_ICONS.END,
              config: {},
              arguments: [],
              ref: newEndId,
            },
          })
          edges.value.push({
            id: `${incoming.source}_${newEndId}`,
            source: incoming.source,
            sourceHandle: incoming.sourceHandle,
            target: newEndId,
            type: 'addable',
          })
        }
      })
      cleanupOrphanedNodes()
      relayout()
      return
    }

    // For non-end nodes: reconnect parent to ALL children (including terminations)
    // EXCEPT for branches, where we want to delete the subtrees instead
    incomingEdges.forEach(incoming => {
      if (
        outgoingEdges.length > 0 &&
        nodeToDelete.type !== 'branch' &&
        nodeToDelete.type !== 'iterator'
      ) {
        // Reconnect parent to all children of deleted node
        outgoingEdges.forEach(outgoing => {
          if (incoming.source !== outgoing.target) {
            edges.value.push({
              id: `${incoming.source}_${outgoing.target}`,
              source: incoming.source,
              sourceHandle: incoming.sourceHandle,
              target: outgoing.target,
              type: 'addable',
            })
          }
        })
      } else {
        // Deleted node had no children OR was a branch: parent needs termination
        const parentNode = nodes.value.find(n => n.id === incoming.source)
        if (parentNode) {
          const newEndId = `end_${incoming.source}_${incoming.sourceHandle || 'default'}`
          nodes.value.push({
            id: newEndId,
            type: 'end',
            position: { x: 0, y: 0 },
            selectable: false,
            data: {
              label: t('builder.nodes.end'),
              nodeType: 'termination',
              icon: DEFAULT_ICONS.END,
              config: {},
              arguments: [],
              ref: newEndId,
            },
          })
          edges.value.push({
            id: `${incoming.source}_${newEndId}`,
            source: incoming.source,
            sourceHandle: incoming.sourceHandle,
            target: newEndId,
            type: 'addable',
          })
        }
      }
    })

    if (nodeToDelete.type === 'trigger') {
      ;({ nodes: nodes.value, edges: edges.value } = bindTriggerReferences(
        nodes.value,
        edges.value,
        [nodeToDelete.data?.ref as string],
      ))
    }

    // Clean up any orphaned nodes (nodes with no incoming edges, except triggers)
    cleanupOrphanedNodes()
    relayout()
  }

  // Points each step's trigger references at the scope its own triggers call
  // for: reached by several, whichever started the run; by one, that
  // trigger. An edge's condition goes by the node it leaves. `gone` names the
  // handles of triggers just removed.
  function bindTriggerReferences(
    nodeList: Node<FlowNodeData>[],
    edgeList: typeof edges.value,
    gone: string[] = [],
  ) {
    const handles = nodeList.filter(n => n.type === 'trigger').map(n => n.data?.ref as string)
    if (!handles.length) return { nodes: nodeList, edges: edgeList }

    const scopeFor = (nodeId: string): [string[], string] | null => {
      const own = triggerAncestors(nodeId, nodeList, edgeList)
      if (own.length > 1) return [[...handles, ...gone], ANY_TRIGGER_SCOPE]
      if (own.length === 1) return [[ANY_TRIGGER_SCOPE, ...gone], own[0]]
      return null
    }

    return {
      nodes: nodeList.map(n => {
        const scope = scopeFor(n.id)
        if (!scope) return n
        const args = rebindArguments(n.data?.arguments as any[], ...scope)
        return args === n.data?.arguments ? n : { ...n, data: { ...n.data, arguments: args } }
      }),
      edges: edgeList.map(e => {
        const scope = scopeFor(e.source)
        if (!scope) return e
        const condition = rebindCondition(e.data?.condition ?? null, ...scope)
        return condition === (e.data?.condition ?? null)
          ? e
          : { ...e, data: { ...e.data, condition } }
      }),
    }
  }

  // The handles of the triggers whose runs reach a node
  function triggerAncestors(
    nodeId: string,
    nodeList: Node<FlowNodeData>[],
    edgeList: typeof edges.value,
  ) {
    const seen = new Set<string>()
    const queue = [nodeId]
    while (queue.length) {
      const id = queue.shift()!
      if (seen.has(id)) continue
      seen.add(id)
      edgeList.filter(e => e.target === id).forEach(e => queue.push(e.source))
    }
    return nodeList
      .filter(n => n.type === 'trigger' && seen.has(n.id))
      .map(n => n.data?.ref as string)
  }

  // The first node every trigger's run reaches: below the join, or the one
  // trigger's first step
  function sharedEntry(nodeList: Node<FlowNodeData>[], edgeList: typeof edges.value) {
    const reach = (from: string) => {
      const order: string[] = []
      const queue = edgeList.filter(e => e.source === from).map(e => e.target)
      while (queue.length) {
        const id = queue.shift()!
        if (order.includes(id)) continue
        order.push(id)
        edgeList.filter(e => e.source === id).forEach(e => queue.push(e.target))
      }
      return order
    }

    const [first, ...rest] = nodeList.filter(n => n.type === 'trigger').map(n => reach(n.id))
    if (!first) return null
    const others = rest.map(r => new Set(r))
    return first.find(id => others.every(o => o.has(id))) ?? null
  }

  // Remove orphaned nodes - nodes with no incoming edges (except triggers which are roots)
  function cleanupOrphanedNodes() {
    let changed = true
    while (changed) {
      changed = false
      const orphanedNodes = nodes.value.filter(node => {
        // Triggers are roots, they don't need incoming edges
        if (node.type === 'trigger') return false
        // Check if this node has any incoming edges
        const hasIncoming = edges.value.some(e => e.target === node.id)
        return !hasIncoming
      })

      if (orphanedNodes.length > 0) {
        changed = true
        orphanedNodes.forEach(orphan => {
          // Remove orphan's outgoing edges
          edges.value = edges.value.filter(e => e.source !== orphan.id)
          // Remove orphan node
          nodes.value = nodes.value.filter(n => n.id !== orphan.id)
          // Remove from automation model if it has an ID
          if (orphan.data?.stepID) {
            automation.value.steps =
              automation.value.steps?.filter((s: any) => s.stepID !== orphan.data.stepID) || []
          }
        })
      }
    }
  }

  // Update node data and save to history
  function updateNodeData(nodeId: string, dataUpdate: Partial<FlowNodeData>) {
    if (readOnly.value) return
    const nodeIndex = nodes.value.findIndex(n => n.id === nodeId)
    if (nodeIndex === -1) return

    const node = nodes.value[nodeIndex]
    const newData = { ...node.data, ...dataUpdate }

    // Replace node in array to trigger Vue reactivity
    nodes.value[nodeIndex] = { ...node, data: newData }

    // Also update the automation model if this is a step with arguments
    if (dataUpdate.arguments && newData.stepID) {
      const step = automation.value.steps?.find((s: any) => s.stepID === newData.stepID)
      if (step) {
        step.arguments = dataUpdate.arguments
      }
    }

    // Update trigger constraints in automation model
    if (dataUpdate.constraints && newData.triggerID) {
      const trigger = automation.value.triggers?.find((t: any) => t.triggerID === newData.triggerID)
      if (trigger) {
        trigger.constraints = dataUpdate.constraints
      }
    }

    saveToHistory()
  }

  // Takes the heights the canvas measured and lays the flow out again when one
  // changed. It is not an edit: the current history entry is rewritten in
  // place, so the TAQ stays as clean or dirty as it was.
  function setNodeHeights(measured: NodeHeights) {
    const changed = Object.entries(measured).some(
      ([id, h]) => Math.abs((nodeHeights.value[id] ?? -1) - h) > 1,
    )
    if (!changed) return

    nodeHeights.value = { ...nodeHeights.value, ...measured }
    if (!nodes.value.length) return

    nodes.value = applyDagreLayout(
      { nodes: nodes.value, edges: edges.value },
      nodeHeights.value,
    ).nodes
    if (historyIndex.value >= 0) history.value[historyIndex.value] = historyEntry()
  }

  // Re-layout nodes after changes
  function relayout() {
    if (nodes.value.length > 0) {
      const layouted = applyDagreLayout(
        { nodes: nodes.value, edges: edges.value },
        nodeHeights.value,
      )
      nodes.value = layouted.nodes
      edges.value = layouted.edges
    }
    saveToHistory()
  }

  // Add a new output branch to an existing branch node (for Else If)
  function addBranchOutput(branchNode: Node<FlowNodeData>) {
    if (readOnly.value) return
    if (branchNode.type !== 'branch') return

    // Generate new end node ID
    const newEndId = `end_${branchNode.id}_${Date.now()}`

    let nextNodes = [...nodes.value]
    let nextEdges = [...edges.value]

    // Add new end node
    nextNodes.push({
      id: newEndId,
      type: 'end',
      position: { x: 0, y: 0 },
      selectable: false,
      data: {
        label: t('builder.nodes.end'),
        nodeType: 'termination',
        icon: DEFAULT_ICONS.END,
        config: {},
        arguments: [],
        ref: newEndId,
      },
    })

    // Find existing edges from this branch to determine insertion position
    // Insert new edge BEFORE the last edge (the "Else" branch)
    const branchEdges = nextEdges.filter(e => e.source === branchNode.id)
    const lastBranchEdgeIndex = nextEdges.findIndex(
      e => e.id === branchEdges[branchEdges.length - 1]?.id,
    )

    const newEdge = {
      id: `${branchNode.id}_${newEndId}`,
      source: branchNode.id,
      target: newEndId,
      type: 'addable',
    }

    // Insert before the last branch edge (Else stays last)
    if (lastBranchEdgeIndex !== -1) {
      nextEdges.splice(lastBranchEdgeIndex, 0, newEdge)
    } else {
      nextEdges.push(newEdge)
    }

    // Re-layout
    const layouted = applyDagreLayout({ nodes: nextNodes, edges: nextEdges }, nodeHeights.value)
    nodes.value = layouted.nodes
    edges.value = layouted.edges

    saveToHistory()
  }

  // Reorder edges for a branch node based on new order
  function reorderBranchEdges(branchNodeId: string, newEdgeOrder: string[]) {
    if (readOnly.value) return
    // Get all edges from this branch
    const branchEdgeIds = new Set(edges.value.filter(e => e.source === branchNodeId).map(e => e.id))

    // Get branch edges
    const branchEdges = edges.value.filter(e => branchEdgeIds.has(e.id))

    // Reorder branch edges according to newEdgeOrder
    const reorderedBranchEdges = newEdgeOrder
      .map(id => branchEdges.find(e => e.id === id))
      .filter(Boolean) as typeof edges.value

    // Find where the first branch edge was in the original array
    const firstBranchIndex = edges.value.findIndex(e => branchEdgeIds.has(e.id))

    // Reconstruct edges array: non-branch edges with reordered branch edges inserted at original position
    const beforeBranch = edges.value
      .slice(0, firstBranchIndex)
      .filter(e => !branchEdgeIds.has(e.id))
    const afterBranch = edges.value.slice(firstBranchIndex).filter(e => !branchEdgeIds.has(e.id))

    edges.value = [...beforeBranch, ...reorderedBranchEdges, ...afterBranch]

    // Re-layout
    const layouted = applyDagreLayout({ nodes: nodes.value, edges: edges.value }, nodeHeights.value)
    nodes.value = layouted.nodes
    edges.value = layouted.edges

    saveToHistory()
  }

  // The triggers a run can start from, in canvas order
  const triggerChoices = computed(() =>
    nodes.value
      .filter(n => n.type === 'trigger')
      .sort((a, b) => (a.position?.x ?? 0) - (b.position?.x ?? 0))
      .map(n => ({ handle: n.data?.ref as string, label: n.data?.label as string })),
  )

  // `entryPoint` names the trigger the run starts from; the server takes the
  // first when it is left out
  async function exec(input?: Record<string, unknown>, entryPoint?: string) {
    const id = automation.value.automationID
    if (!id || id === '0') return

    running.value = true
    traceStatus.value = 'running'
    traceFrames.value = []
    traceExecution.value = null

    try {
      // ExecAndWait blocks until the automation completes
      const result = await $AutomationAPI.ngAutomationExec({
        automationID: id,
        trace: true,
        ...(entryPoint ? { entryPoint } : {}),
        ...(input ? { input } : {}),
      })

      // Extract execution result from response
      const execResult: ExecutionResult = result?.response ?? result
      traceExecution.value = execResult

      // Fetch execution trace frames
      if (execResult?.executionID) {
        try {
          const traceResponse = await $AutomationAPI.ngAutomationExecutionTrace({
            automationID: id,
            executionID: execResult.executionID,
          })
          traceFrames.value = traceResponse?.response ?? traceResponse ?? []
        } catch (traceErr) {
          console.error('Failed to fetch trace:', traceErr)
        }
      }

      if (execResult?.status === 'failed') {
        traceStatus.value = 'failed'
        $toast?.toastDanger(runErrorDetail(execResult.error), t('builder.toast.runError.summary'))
      } else {
        traceStatus.value = 'completed'
        $toast?.toastSuccess(t('builder.toast.run.detail'), t('builder.toast.run.summary'))
      }
    } catch (e: any) {
      console.error('Failed to execute automation:', e)
      traceStatus.value = 'failed'
      $toast?.toastDanger(
        e?.message || t('builder.toast.runError.detail'),
        t('builder.toast.runError.summary'),
      )
    } finally {
      running.value = false
    }
  }

  // A failed run's toast names the step it stopped on by the node's label
  function runErrorDetail(runError?: string) {
    const trace = indexTrace(traceFrames.value)
    return describeRunError(
      runError,
      traceFrames.value,
      frame => {
        const node = nodes.value.find(n => traceFrameFor(n, trace) === frame)
        return (node?.data?.label as string) || ''
      },
      {
        step: (step, message) => t('builder.toast.runError.step', { step, message }),
        noMessage: t('builder.toast.runError.detail'),
      },
    )
  }

  /**
   * Clear active trace overlay.
   */
  function clearTrace() {
    traceFrames.value = []
    traceExecution.value = null
    traceStatus.value = 'idle'
  }

  /**
   * Map step handle → StackFrame for quick lookup by flow nodes.
   * The backend StackFrame.handle matches the step handle (e.g., "step_3").
   */
  const traceByHandle = computed(() => {
    const map = new Map<string, StackFrame>()
    for (const frame of traceFrames.value) {
      if (frame.handle) {
        map.set(frame.handle, frame)
      }
    }
    return map
  })

  /**
   * Walk edges backward from a node to find all upstream step nodes,
   * then look up each step's function definition to get its results.
   */
  function getUpstreamResults(nodeId: string) {
    const store = useAutomationStore()
    const upstream: Array<{
      handle: string
      label: string
      icon?: IconDef
      hue?: string
      connector?: { name: string; logo: IconDef }
      results?: Array<{
        name: string
        sourceName: string
        types: string[]
        expandable?: boolean
        namespaceID?: string
        moduleID?: string
        workflowID?: string
      }>
      properties?: Array<{
        name: string
        sourceName: string
        types: string[]
        expandable?: boolean
        namespaceID?: string
        moduleID?: string
        workflowID?: string
      }>
      description?: string
    }> = []

    // Walk backward through edges to find all ancestor nodes
    const visited = new Set<string>()
    const queue = [nodeId]

    while (queue.length > 0) {
      const currentId = queue.shift()!
      if (visited.has(currentId)) continue
      visited.add(currentId)

      const incomingEdges = edges.value.filter(e => e.target === currentId)
      for (const edge of incomingEdges) {
        queue.push(edge.source)
      }
    }

    // Remove the node itself from visited
    visited.delete(nodeId)

    const EXPANDABLE_TYPES = [
      'ComposeRecord',
      'SystemUser',
      'SystemRole',
      'SystemApplication',
      'ComposeNamespace',
      'ComposeModule',
      'ComposePage',
      'HttpRequest',
    ]

    // Helper: resolve a trigger constraint value by property name
    function getTriggerConstraintValue(nodeData: any, propName: string): string | null {
      const constraints = nodeData?.constraints || []
      const c = constraints.find((cc: any) => cc.name === propName)
      return c?.values?.[0]?.['@value'] ?? null
    }

    // A constraint may name its resource by handle, which no lookup by ID takes
    const idOrNull = (v: string | null) => (v && /^\d+$/.test(v) ? v : null)

    // Helper: resolve a function argument value by argument name
    function getFunctionArgumentValue(nodeData: any, argName: string): string | null {
      const args = nodeData?.arguments || []
      const a = args.find((aa: any) => aa.argumentName === argName)
      if (!a) return null

      // If entered manually in UI, expressions may be wrapped in quotes
      if (a.expr && typeof a.expr === 'string' && a.expr.startsWith('"') && a.expr.endsWith('"')) {
        return a.expr.slice(1, -1)
      }
      return a.expr || a.source || a.value || null
    }

    // Top-level scope vars injected by the server for every execution
    // (server/automation/service/ng_automation.go injectIdentities). Kept flat
    // so each click emits {scope:'invoker', source:'email'} which maps directly
    // to how the runtime resolves these names.
    const SYSTEM_USER_FIELDS = [
      { name: t('builder.referencePanel.systemUser.userID'), sourceName: 'userID', types: ['ID'] },
      {
        name: t('builder.referencePanel.systemUser.email'),
        sourceName: 'email',
        types: ['String'],
      },
      { name: t('builder.referencePanel.systemUser.name'), sourceName: 'name', types: ['String'] },
      {
        name: t('builder.referencePanel.systemUser.username'),
        sourceName: 'username',
        types: ['String'],
      },
      {
        name: t('builder.referencePanel.systemUser.handle'),
        sourceName: 'handle',
        types: ['Handle'],
      },
      {
        name: t('builder.referencePanel.systemUser.emailConfirmed'),
        sourceName: 'emailConfirmed',
        types: ['Boolean'],
      },
      {
        name: t('builder.referencePanel.systemUser.createdAt'),
        sourceName: 'createdAt',
        types: ['DateTime'],
      },
      {
        name: t('builder.referencePanel.systemUser.updatedAt'),
        sourceName: 'updatedAt',
        types: ['DateTime'],
      },
      {
        name: t('builder.referencePanel.systemUser.deletedAt'),
        sourceName: 'deletedAt',
        types: ['DateTime'],
      },
      {
        name: t('builder.referencePanel.systemUser.suspendedAt'),
        sourceName: 'suspendedAt',
        types: ['DateTime'],
      },
    ]

    upstream.push(
      {
        handle: 'invoker',
        label: t('builder.referencePanel.invoker'),
        description: t('builder.referencePanel.invokerDescription'),
        icon: { type: 'name', value: 'user' },
        hue: hueOfHeading('access'),
        properties: SYSTEM_USER_FIELDS,
      },
      {
        handle: 'runner',
        label: t('builder.referencePanel.runner'),
        description: t('builder.referencePanel.runnerDescription'),
        icon: { type: 'name', value: 'id-card' },
        hue: hueOfHeading('access'),
        properties: SYSTEM_USER_FIELDS,
      },
    )

    const triggerGroups: typeof upstream = []
    let triggerAt = -1

    // For each ancestor node, look up results (functions) or properties (triggers)
    for (const ancestorId of visited) {
      const node = nodes.value.find(n => n.id === ancestorId)
      if (!node || node.type === 'end') continue

      if (node.type === 'trigger') {
        if (triggerAt < 0) triggerAt = upstream.length

        // Look up trigger definition for properties
        const eventType = node.data?.nodeType
        const resourceType = node.data?.resourceType

        // Agent trigger: properties come from the node's own inputSchema, not the catalog.
        // Each TAQ declares its own params, so the catalog definition is empty.
        if (eventType === 'onAgentic' || resourceType === 'automation:trigger:agentic') {
          const schema =
            (node.data?.inputSchema as Array<{ name: string; type: string }> | undefined) || []
          if (!schema.length) continue

          triggerGroups.push({
            handle: node.data?.ref || ancestorId,
            label: node.data?.label || t('builder.referencePanel.agentInvoked'),
            description: (node.data?.description as string | undefined) || undefined,
            icon: node.data?.icon as IconDef | undefined,
            ...triggerTile(eventType, resourceType, store.triggers),
            properties: schema
              .filter(p => p.name)
              .map(p => ({
                name: p.name,
                sourceName: p.name,
                types: p.type ? [p.type] : [],
              })),
          })
          continue
        }

        const triggerDef = store.triggers.find(
          t => t.eventType === eventType && (!resourceType || t.resourceType === resourceType),
        )
        if (!triggerDef?.properties?.length) continue

        triggerGroups.push({
          handle: node.data?.ref || ancestorId,
          label: node.data?.label || triggerDef.meta?.short || triggerDef.eventType,
          description:
            (node.data?.description as string | undefined) ||
            triggerDef.meta?.description ||
            undefined,
          icon: (triggerDef.meta?.icon || node.data?.icon) as IconDef | undefined,
          ...triggerTile(eventType, resourceType, store.triggers),
          properties: triggerDef.properties.map(p => {
            const result: any = {
              name: p.meta?.short || p.name,
              sourceName: p.name,
              types: p.type ? [p.type] : [],
            }

            // Mark structurally complex types as expandable
            if (result.types.some((t: string) => EXPANDABLE_TYPES.includes(t))) {
              result.expandable = true

              if (result.types.includes('ComposeRecord')) {
                result.namespaceID = idOrNull(getTriggerConstraintValue(node.data, 'namespace'))
                result.moduleID = idOrNull(getTriggerConstraintValue(node.data, 'module'))
              }
            }

            return result
          }),
        })
      } else {
        // Look up function definition for results
        const funcDef = store.functions.find(f => f.ref === node.data?.nodeType)
        if (!funcDef?.results?.length) continue

        upstream.push({
          handle: node.data?.ref || ancestorId,
          label: node.data?.label || funcDef.meta?.short || funcDef.ref,
          description:
            (node.data?.description as string | undefined) ||
            funcDef.meta?.description ||
            undefined,
          icon: (funcDef.meta?.icon || node.data?.icon) as IconDef | undefined,
          ...stepTile(funcDef.ref, store.functions),
          results: funcDef.results.map(r => {
            const result: any = {
              name: r.argumentName,
              sourceName: r.argumentName,
              types: r.types || [],
            }

            // Mark structurally complex types as expandable
            if (result.types.some((t: string) => EXPANDABLE_TYPES.includes(t))) {
              result.expandable = true

              if (result.types.includes('ComposeRecord')) {
                result.namespaceID = getFunctionArgumentValue(node.data, 'namespace')
                result.moduleID = getFunctionArgumentValue(node.data, 'module')
              }
            }

            // The Run Workflow result is an opaque Vars blob; expand it into the
            // selected workflow's declared outputs (results.<field>).
            if (funcDef.ref === 'workflowExec') {
              result.expandable = true
              result.workflowID = getFunctionArgumentValue(node.data, 'workflow')
            }

            return result
          }),
        })
      }
    }

    // Reached by several triggers, their properties are one group, read from
    // whichever trigger started the run
    if (triggerGroups.length > 1) {
      upstream.splice(triggerAt, 0, mergeTriggerGroups(triggerGroups))
    } else {
      upstream.splice(triggerAt, 0, ...triggerGroups)
    }

    return upstream
  }

  // One reference group for several triggers, read from whichever started the
  // run: each property once, telling which triggers do not provide it
  function mergeTriggerGroups(groups: any[]) {
    const merged = new Map<string, { property: any; from: number[] }>()
    groups.forEach((g, i) => {
      for (const p of g.properties || []) {
        const m = merged.get(p.sourceName)
        if (!m) {
          merged.set(p.sourceName, { property: { ...p }, from: [i] })
          continue
        }
        m.from.push(i)
        // a record's fields come from one module; triggers on different ones have none in common
        if (m.property.namespaceID !== p.namespaceID) m.property.namespaceID = null
        if (m.property.moduleID !== p.moduleID) m.property.moduleID = null
      }
    })

    const label = (ii: number[]) => ii.map(i => groups[i].label).join(', ')

    return {
      handle: ANY_TRIGGER_SCOPE,
      label: t('builder.referencePanel.anyTrigger'),
      description: t('builder.referencePanel.anyTriggerDescription', { count: groups.length }),
      icon: DEFAULT_ICONS.TRIGGER,
      hue: hueOfHeading('automation'),
      properties: [...merged.values()].map(({ property, from }) => {
        const missing = groups.map((_, i) => i).filter(i => !from.includes(i))
        if (!missing.length) return property
        return {
          ...property,
          availability:
            missing.length === 1
              ? t('builder.referencePanel.notFrom', { triggers: label(missing) })
              : t('builder.referencePanel.onlyFrom', { triggers: label(from) }),
        }
      }),
    }
  }

  // Update the condition on an edge (for branch conditions)
  function updateEdgeCondition(edgeId: string, condition: Record<string, unknown> | null) {
    if (readOnly.value) return
    const edgeIndex = edges.value.findIndex(e => e.id === edgeId)
    if (edgeIndex === -1) return

    edges.value[edgeIndex] = {
      ...edges.value[edgeIndex],
      data: { ...edges.value[edgeIndex].data, condition },
    }

    saveToHistory()
  }

  // Update the gateway type (gatewayExclusive/gatewayInclusive) for a branch node
  /**
   * Replace a node with a different node type, preserving its position in the flow (edges).
   * Resets arguments and updates the automation model accordingly.
   */
  function replaceNode(nodeId: string, newNodeType: NodeType) {
    if (readOnly.value) return
    const nodeIndex = nodes.value.findIndex(n => n.id === nodeId)
    if (nodeIndex === -1) return

    const oldNode = nodes.value[nodeIndex]
    const isBranch =
      newNodeType.id === 'branch' ||
      newNodeType.type === 'condition' ||
      newNodeType.ref === 'gateway'
    const isIterator = newNodeType.kind === 'iterator'
    const isTrigger = newNodeType.type === 'trigger'
    const hasTwoOutputs = isBranch || isIterator

    let newVueFlowType = 'step'
    if (isBranch) newVueFlowType = 'branch'
    else if (isIterator) newVueFlowType = 'iterator'
    else if (isTrigger) newVueFlowType = 'trigger'

    const gatewayRef = newNodeType.ref?.startsWith('gateway') ? newNodeType.ref : 'gatewayExclusive'

    // Determine new nodeType value for data
    const newDataNodeType = isBranch
      ? gatewayRef
      : isTrigger
        ? newNodeType.eventType || newNodeType.ref || ''
        : newNodeType.ref || ''

    // Update automation model
    if (oldNode.type === 'trigger' && oldNode.data?.triggerID) {
      // Update existing trigger in automation model
      const trigger = automation.value.triggers?.find(
        (t: any) => t.triggerID === oldNode.data.triggerID,
      )
      if (trigger) {
        trigger.eventType = newNodeType.eventType || newNodeType.ref || ''
        trigger.resourceType = newNodeType.resourceType || ''
        trigger.constraints = []
        trigger.input = {}
        trigger.meta = {
          short: newNodeType.label,
          description: newNodeType.description || '',
        }
      }
    } else if (oldNode.data?.stepID) {
      // Update existing step in automation model
      const step = automation.value.steps?.find((s: any) => s.stepID === oldNode.data.stepID)
      if (step) {
        step.kind = isIterator ? 'iterator' : isBranch ? gatewayRef : 'function'
        step.ref = isIterator
          ? newNodeType.ref || ''
          : isBranch
            ? gatewayRef
            : newNodeType.ref || ''
        step.arguments = []
        step.meta = {
          short: newNodeType.label,
          description: newNodeType.description || '',
        }
      }
    }

    // Seed default arguments from function/trigger segments (mirrors addNode logic)
    const store = useAutomationStore()
    let defaultArguments: any[] = []
    let defaultConfig: Record<string, any> = {}

    if (isTrigger) {
      const dbTrigger = store.triggers.find(
        t =>
          t.eventType === (newNodeType.eventType || newNodeType.ref) &&
          (!newNodeType.resourceType || t.resourceType === newNodeType.resourceType),
      )
      if (dbTrigger?.segments) {
        dbTrigger.segments.forEach(seg => {
          seg.sections?.forEach(sec => {
            sec.elements?.forEach(el => {
              const elInput = el.input as any
              if (elInput && elInput.default !== undefined && elInput.argument) {
                defaultConfig[elInput.argument] = elInput.default
              }
            })
          })
        })
      }
    } else if (!isBranch) {
      const dbFunction = store.functions.find(f => f.ref === newNodeType.ref)
      if (dbFunction?.segments) {
        dbFunction.segments.forEach(seg => {
          seg.sections?.forEach(sec => {
            sec.elements?.forEach(el => {
              const elInput = el.input as any
              if (elInput && elInput.default !== undefined && elInput.argument) {
                const param = dbFunction.parameters?.find(p => p.argumentName === elInput.argument)
                defaultArguments.push({
                  argumentName: elInput.argument,
                  type: param?.types?.[0] || 'Any',
                  value: elInput.default,
                })
              }
            })
          })
        })
      }
    }

    // Build updated node data
    const newData: FlowNodeData = {
      ...oldNode.data,
      label: newNodeType.label,
      description: newNodeType.description,
      icon: newNodeType.icon,
      nodeType: newDataNodeType,
      arguments: [...defaultArguments],
      config: { ...defaultConfig },
      constraints: isTrigger ? [] : undefined,
      resourceType: isTrigger ? newNodeType.resourceType || '' : undefined,
    }

    // Replace the node in the array (type may change, e.g. step→branch)
    nodes.value[nodeIndex] = {
      ...oldNode,
      type: newVueFlowType,
      data: newData,
    }

    const oldHasTwoOutputs = oldNode.type === 'branch' || oldNode.type === 'iterator'

    // If switching to a two-output type and the node currently has a single outgoing edge,
    // add a second output (end node)
    if (hasTwoOutputs && !oldHasTwoOutputs) {
      const outgoingEdges = edges.value.filter(e => e.source === nodeId)
      if (outgoingEdges.length === 1) {
        const newEndId = `end_${nodeId}_${Date.now()}`
        nodes.value.push({
          id: newEndId,
          type: 'end',
          position: { x: 0, y: 0 },
          selectable: false,
          data: {
            label: t('builder.nodes.end'),
            nodeType: 'termination',
            icon: DEFAULT_ICONS.END,
            config: {},
            arguments: [],
            ref: newEndId,
          },
        })
        edges.value.push({
          id: `${nodeId}_${newEndId}`,
          source: nodeId,
          target: newEndId,
          type: 'addable',
        })
      }
    }

    // If switching FROM a two-output type to a single-output type, collapse extra outputs:
    // keep only the first outgoing edge and orphan-cleanup the rest
    if (!hasTwoOutputs && oldHasTwoOutputs) {
      const outgoingEdges = edges.value.filter(e => e.source === nodeId)
      if (outgoingEdges.length > 1) {
        // Keep first edge, remove the rest
        const edgesToRemove = outgoingEdges.slice(1).map(e => e.id)
        edges.value = edges.value.filter(e => !edgesToRemove.includes(e.id))
        // Also remove any condition data from the kept edge
        const keptEdge = edges.value.find(e => e.source === nodeId)
        if (keptEdge?.data?.condition) {
          keptEdge.data = { ...keptEdge.data, condition: null }
        }
        cleanupOrphanedNodes()
      }
    }

    relayout()
  }

  function updateGatewayType(nodeId: string, newGatewayRef: string) {
    if (readOnly.value) return
    const node = nodes.value.find(n => n.id === nodeId)
    if (!node) return

    // Resolve label and description for the new gateway type
    const isExclusive = newGatewayRef === 'gatewayExclusive'
    const label = isExclusive
      ? t('builder.nodePicker.nodes.branches.exclusive.label')
      : t('builder.nodePicker.nodes.branches.inclusive.label')
    const description = isExclusive
      ? t('builder.nodePicker.nodes.branches.exclusive.description')
      : t('builder.nodePicker.nodes.branches.inclusive.description')

    // Directly mutate node data properties for VueFlow reactivity
    node.data = {
      ...node.data,
      nodeType: newGatewayRef,
      label,
      description,
      icon: branchIcon(newGatewayRef),
    }

    // Also update the automation model
    if (node.data?.stepID) {
      const step = automation.value.steps?.find((s: any) => s.stepID === node.data.stepID)
      if (step) {
        step.ref = newGatewayRef
        step.kind = newGatewayRef
        step.meta = { ...step.meta, short: label, description }
      }
    }

    saveToHistory()
  }

  // The properties a run takes as input: the named trigger's, or every
  // trigger's when none is named
  function getTriggerProperties(entryPoint?: string) {
    const store = useAutomationStore()
    const allProperties = new Map<string, any>()

    // Helper: resolve a trigger constraint value by property name
    function getTriggerConstraintValue(nodeData: any, propName: string): string | null {
      const constraints = nodeData?.constraints || []
      const c = constraints.find((cc: any) => cc.name === propName)
      return c?.values?.[0]?.['@value'] ?? null
    }

    // A constraint value an ID picker can take: a constraint may name its
    // resource by handle, which no picker resolves
    const pickerTypes = ['ComposeNamespace', 'ComposeModule', 'ComposeRecord', 'ComposePage']
    function getTriggerConstraintID(nodeData: any, propName: string): string | null {
      const v = getTriggerConstraintValue(nodeData, propName)
      return v && /^\d+$/.test(v) ? v : null
    }

    nodes.value
      .filter(n => n.type === 'trigger' && (!entryPoint || n.data?.ref === entryPoint))
      .forEach(node => {
        const eventType = node.data?.nodeType
        const resourceType = node.data?.resourceType
        const triggerDef = store.triggers.find(
          t => t.eventType === eventType && (!resourceType || t.resourceType === resourceType),
        )

        // Triggers that declare their own input schema (agentic + manual schema triggers)
        if (
          eventType === 'onAgentic' ||
          resourceType === 'automation:trigger:agentic' ||
          resourceType?.startsWith('automation:trigger-definition:')
        ) {
          const schema: Array<{
            name: string
            type: string
            required?: boolean
            description?: string
          }> = node.data?.inputSchema || []
          schema
            .filter(p => p.name)
            .forEach(p => {
              if (!allProperties.has(p.name)) {
                allProperties.set(p.name, {
                  name: p.name,
                  type: p.type || 'String',
                  required: !!p.required,
                  meta: { short: p.name, description: p.description || '' },
                })
              }
            })
          return
        }

        if (triggerDef?.properties) {
          // A catalog value is required when a step on this trigger's lane reads it
          const reads = triggerReads(nodes.value, edges.value, node.data?.ref as string)
          triggerDef.properties.forEach((p: any) => {
            // Store by name to deduplicate overlapping properties across triggers
            if (!allProperties.has(p.name)) {
              const readBy = reads.get(p.name) || []
              const prop: any = {
                name: p.name,
                type: p.type || 'String',
                defaultValue: pickerTypes.includes(p.type)
                  ? getTriggerConstraintID(node.data, p.name)
                  : getTriggerConstraintValue(node.data, p.name),
                meta: p.meta || {},
                required: readBy.length > 0,
                readBy,
              }

              // Extract namespace and module if it's a ComposeRecord
              if (prop.type === 'ComposeRecord') {
                prop.namespaceID = getTriggerConstraintID(node.data, 'namespace')
                prop.moduleID = getTriggerConstraintID(node.data, 'module')
              }

              allProperties.set(p.name, prop)
            }
          })
        }
      })

    const propertyOrder = ['namespace', 'module', 'record', 'oldRecord', 'user', 'oldUser']
    return Array.from(allProperties.values()).sort((a, b) => {
      const indexA = propertyOrder.indexOf(a.name)
      const indexB = propertyOrder.indexOf(b.name)

      if (indexA !== -1 && indexB !== -1) return indexA - indexB
      if (indexA !== -1) return -1
      if (indexB !== -1) return 1

      return a.name.localeCompare(b.name)
    })
  }

  // The trigger a run starts from, for the Run dialog's line above its inputs:
  // its label, its event, and the namespace and module its
  // constraints fix by ID (null when it leaves either open or names it by
  // handle, and the dialog offers pickers instead)
  function getRunTrigger(entryPoint?: string) {
    const store = useAutomationStore()
    const node = nodes.value.find(
      n => n.type === 'trigger' && (!entryPoint || n.data?.ref === entryPoint),
    )
    if (!node) return null

    const eventType = node.data?.nodeType
    const resourceType = node.data?.resourceType
    const triggerDef = store.triggers.find(
      t => t.eventType === eventType && (!resourceType || t.resourceType === resourceType),
    )
    const constraintID = (name: string) => {
      const c = (node.data?.constraints || []).find((cc: any) => cc.name === name)
      const v = c?.values?.[0]?.['@value']
      return v && /^\d+$/.test(String(v)) ? String(v) : null
    }

    return {
      label: node.data?.label || triggerDef?.meta?.short || eventType || '',
      event: triggerDef?.meta?.short || eventType || '',
      namespaceID: constraintID('namespace'),
      moduleID: constraintID('module'),
    }
  }

  return {
    // State
    automation,
    nodes,
    edges,
    loading,
    loadError,
    saving,
    running,

    // Trace state
    traceFrames,
    traceExecution,
    traceStatus,
    traceByHandle,

    // Computed
    name,
    enabled,
    automationId,
    isSaved,
    projectStatus,
    projectName,
    projectNamespaceID,
    readOnly,
    locked,
    mayRun,
    isEmpty,
    canUndo,
    canRedo,
    isDirty,

    // Actions
    load,
    save,
    setNodeHeights,
    conflict,
    handleOverwrite,
    exec,
    clearTrace,
    reset,
    undo,
    redo,
    addNode,
    addBranchOutput,
    reorderBranchEdges,
    deleteNode,
    replaceNode,
    updateNodeData,
    updateEdgeCondition,
    updateGatewayType,
    updateSettings,
    saveSettings,
    saveToHistory,
    getUpstreamResults,
    getTriggerProperties,
    getRunTrigger,
    triggerChoices,
  }
}
